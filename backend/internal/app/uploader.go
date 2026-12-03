package app

// The phone upload server is a second, separate listener on the local network.
// It offers nothing but photo upload, is off until switched on from the app,
// switches itself off after a while, and needs the secret code in its address.
// The main application keeps listening on this computer only.

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"errors"
	"log"
	"math/big"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"ptbji/internal/photos"
)

//go:embed mobile.html
var mobilePage []byte

const (
	// No look-alike characters: the code is typed on a phone.
	codeAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	codeLength   = 8
	// Wrong codes allowed before the server switches itself off.
	maxWrongCodes = 30
)

type uploader struct {
	mu       sync.Mutex
	server   *fiber.App
	listener net.Listener
	code     string
	urls     []string
	expires  time.Time
	timer    *time.Timer
	wrong    int
	notice   string // why it switched itself off
}

type uploadStatus struct {
	Enabled bool       `json:"enabled"`
	URLs    []string   `json:"urls"`
	Expires *time.Time `json:"expires_at"`
	Notice  string     `json:"notice"`
	// Available is false on a server, where no phone shares its network.
	Available bool `json:"available"`
}

func (u *uploader) status() uploadStatus {
	u.mu.Lock()
	defer u.mu.Unlock()
	s := uploadStatus{URLs: []string{}, Notice: u.notice}
	if u.server != nil {
		expires := u.expires
		s.Enabled, s.URLs, s.Expires = true, slices.Clone(u.urls), &expires
	}
	return s
}

func newCode() (string, error) {
	code := make([]byte, codeLength)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			return "", err
		}
		code[i] = codeAlphabet[n.Int64()]
	}
	return string(code), nil
}

// lanHosts lists this computer's private IPv4 addresses.
func lanHosts() []string {
	hosts := []string{}
	interfaces, err := net.Interfaces()
	if err != nil {
		return hosts
	}
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || i.Flags&net.FlagPointToPoint != 0 {
			continue
		}
		addrs, err := i.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if n, ok := addr.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				hosts = append(hosts, n.IP.String())
			}
		}
	}
	return hosts
}

func (a *App) startUploader() error {
	u := &a.upload
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.server != nil {
		return nil
	}
	host, port, err := net.SplitHostPort(a.cfg.UploadAddr)
	if err != nil {
		return err
	}
	hosts := []string{host}
	if host == "" || host == "0.0.0.0" {
		if hosts = lanHosts(); len(hosts) == 0 {
			return fiber.NewError(409, "komputer ini tidak tersambung ke jaringan lokal")
		}
	}
	code, err := newCode()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", a.cfg.UploadAddr)
	if err != nil {
		log.Printf("upload server: %v", err)
		return fiber.NewError(409, "port upload "+port+" sedang dipakai program lain")
	}
	server := a.uploadRouter(code)
	u.server, u.listener, u.code, u.wrong, u.notice = server, listener, code, 0, ""
	u.urls = nil
	for _, h := range hosts {
		u.urls = append(u.urls, "http://"+net.JoinHostPort(h, port)+"/"+code)
	}
	u.expires = time.Now().Add(a.cfg.UploadTTL)
	u.timer = time.AfterFunc(a.cfg.UploadTTL, func() { a.stopUploader(code, "waktu habis") })
	go func() {
		if err := server.Listener(listener); err != nil && !errors.Is(err, net.ErrClosed) {
			log.Printf("upload server: %v", err)
		}
	}()
	return nil
}

// stopUploader switches off the server that uses code, or any server if code is
// empty.
func (a *App) stopUploader(code, notice string) {
	u := &a.upload
	u.mu.Lock()
	server, listener := u.server, u.listener
	if server == nil || (code != "" && code != u.code) {
		u.mu.Unlock()
		return
	}
	u.server, u.listener, u.code, u.notice = nil, nil, "", notice
	u.timer.Stop()
	// Free the port at once, even if the server has not started serving yet.
	_ = listener.Close()
	u.mu.Unlock()
	// Open connections are already useless: the code no longer matches.
	if err := server.ShutdownWithTimeout(3 * time.Second); err != nil && !errors.Is(err, net.ErrClosed) {
		log.Printf("upload server stop: %v", err)
	}
}

// checkCode reports whether given is the current code and counts failures.
func (a *App) checkCode(own, given string) bool {
	u := &a.upload
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.code != own || time.Now().After(u.expires) {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(given), []byte(own)) == 1 {
		return true
	}
	if u.wrong++; u.wrong == maxWrongCodes {
		go a.stopUploader(own, "dimatikan karena terlalu banyak kode salah")
	}
	return false
}

func (a *App) uploadRouter(code string) *fiber.App {
	f := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		BodyLimit:             photos.MaxBytes + 1<<20,
		ReadTimeout:           2 * time.Minute,
		IdleTimeout:           10 * time.Second,
		ErrorHandler:          jsonError,
	})
	guard := func(c *fiber.Ctx) error {
		given := c.Params("code")
		// Icons a browser asks for by itself are not guesses.
		if strings.Contains(given, ".") || !a.checkCode(code, given) {
			return fiber.NewError(404, "alamat salah atau upload sudah dimatikan")
		}
		c.Set("Cache-Control", "no-store")
		c.Set("Referrer-Policy", "no-referrer")
		return c.Next()
	}
	f.Get("/:code", guard, func(c *fiber.Ctx) error {
		c.Type("html", "utf-8")
		return c.Send(mobilePage)
	})
	f.Get("/:code/status", guard, a.phoneStatus)
	f.Post("/:code/photos", guard, a.receivePhoto)
	f.Delete("/:code/photos/:folder/:name", guard, a.removePhoto)
	return f
}

// phoneStatus gives the phone page what it needs: the counts and what to take
// next, not the file names.
func (a *App) phoneStatus(c *fiber.Ctx) error {
	out, err := a.overview(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"training": len(out.Training), "training_target": out.TrainingTarget,
		"next": out.Next, "slots": out.Slots,
	})
}

func (a *App) getUpload(c *fiber.Ctx) error {
	s := a.upload.status()
	s.Available = a.cfg.UploadLAN
	return c.JSON(s)
}

func (a *App) setUpload(c *fiber.Ctx) error {
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := parse(c, &in); err != nil {
		return err
	}
	if in.Enabled {
		if !a.cfg.UploadLAN {
			return fiber.NewError(409, "upload lewat jaringan lokal dimatikan di server ini, buka alamat /hp di HP")
		}
		if err := a.startUploader(); err != nil {
			return err
		}
	} else {
		a.stopUploader("", "")
	}
	return c.JSON(a.upload.status())
}
