package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

const (
	sessionCookie = "ptbji_session"
	failWindow    = 15 * time.Minute
	failPerIP     = 8  // wrong passwords per address per window
	failAnywhere  = 40 // wrong passwords from all addresses, a backstop
)

// loginLimiter counts wrong passwords in memory. A restart forgets them.
type loginLimiter struct {
	mu    sync.Mutex
	perIP map[string][]time.Time
	all   []time.Time
}

func recent(list []time.Time, now time.Time) []time.Time {
	i := 0
	for i < len(list) && now.Sub(list[i]) > failWindow {
		i++
	}
	return list[i:]
}

func (l *loginLimiter) blocked(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.all = recent(l.all, now)
	l.perIP[ip] = recent(l.perIP[ip], now)
	return len(l.perIP[ip]) >= failPerIP || len(l.all) >= failAnywhere
}

func (l *loginLimiter) fail(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.perIP[ip] = append(recent(l.perIP[ip], now), now)
	l.all = append(recent(l.all, now), now)
}

func (a *App) authEnabled() bool { return a.cfg.AuthPassword != "" }

// clientIP is the address used for the login limit. Behind one trusted proxy
// that is the last X-Forwarded-For entry, the one the proxy added itself.
func (a *App) clientIP(c *fiber.Ctx) string {
	if a.cfg.TrustProxy {
		parts := strings.Split(c.Get("X-Forwarded-For"), ",")
		if last := strings.TrimSpace(parts[len(parts)-1]); last != "" {
			// The header memory is reused for the next request, and this string
			// becomes a map key: copy it.
			return strings.Clone(last)
		}
	}
	return c.IP()
}

// same compares in constant time and without revealing the length.
func same(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (a *App) hasSession(c *fiber.Ctx) bool {
	token := c.Cookies(sessionCookie)
	if token == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
	defer cancel()
	var ok bool
	err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sessions WHERE id_hash = $1 AND expires_at > now())`,
		hashToken(token)).Scan(&ok)
	return err == nil && ok
}

// requireLogin is placed in front of everything that is not public.
func (a *App) requireLogin(c *fiber.Ctx) error {
	if !a.authEnabled() || a.hasSession(c) {
		return c.Next()
	}
	if c.Path() == "/hp" {
		return c.Redirect("/?next=/hp") // a phone opened the address directly
	}
	return fiber.NewError(401, "silakan login")
}

func (a *App) sessionStatus(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"required": a.authEnabled(), "authenticated": !a.authEnabled() || a.hasSession(c)})
}

func (a *App) login(c *fiber.Ctx) error {
	if !a.authEnabled() {
		return c.JSON(fiber.Map{"required": false, "authenticated": true})
	}
	var in struct{ User, Password string }
	if err := parse(c, &in); err != nil {
		return err
	}
	ip, now := a.clientIP(c), time.Now()
	if a.limiter.blocked(ip, now) {
		return fiber.NewError(429, "terlalu banyak percobaan salah, coba lagi sekitar 15 menit")
	}
	// Both are always compared, so the answer does not say which one was wrong.
	userOK, passOK := same(in.User, a.cfg.AuthUser), same(in.Password, a.cfg.AuthPassword)
	if !userOK || !passOK {
		a.limiter.fail(ip, now)
		time.Sleep(time.Second) // slows down guessing
		return fiber.NewError(401, "nama atau password salah")
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := now.Add(a.cfg.SessionTTL)
	if _, err := a.db.Exec(c.Context(), `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
		return err
	}
	if _, err := a.db.Exec(c.Context(), `INSERT INTO sessions (id_hash, expires_at) VALUES ($1, $2)`, hashToken(token), expires); err != nil {
		return err
	}
	c.Cookie(&fiber.Cookie{
		Name: sessionCookie, Value: token, Path: "/", Expires: expires,
		HTTPOnly: true, Secure: a.cfg.CookieSecure, SameSite: "Lax",
	})
	return c.JSON(fiber.Map{"required": true, "authenticated": true})
}

func (a *App) logout(c *fiber.Ctx) error {
	if token := c.Cookies(sessionCookie); token != "" {
		if _, err := a.db.Exec(c.Context(), `DELETE FROM sessions WHERE id_hash = $1`, hashToken(token)); err != nil {
			return err
		}
	}
	c.Cookie(&fiber.Cookie{Name: sessionCookie, Value: "", Path: "/", Expires: time.Unix(0, 0), HTTPOnly: true, Secure: a.cfg.CookieSecure, SameSite: "Lax"})
	return c.JSON(fiber.Map{"authenticated": false})
}

// sameOrigin refuses writes that another website started in the browser.
func sameOrigin(c *fiber.Ctx) bool {
	origin := c.Get(fiber.HeaderOrigin)
	if origin == "" {
		return true // not a browser request, or a same-site GET
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host == c.Hostname() // the Host header, with its port
}
