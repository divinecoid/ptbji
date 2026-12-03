// Package config reads settings from environment variables.
package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"ptbji/internal/gate"
	"ptbji/internal/verify"
)

type Config struct {
	Addr          string
	DatabaseURL   string
	VisionURL     string
	DataDir       string
	WebDir        string
	AllowedHosts  []string
	SupervisorPIN string
	// Login for the whole application. Off while AuthPassword is empty, which is
	// only meant for a computer nobody else can reach. RequireAuth makes the
	// server refuse to start without a password.
	AuthUser     string
	AuthPassword string
	RequireAuth  bool
	CookieSecure bool // send the session cookie over HTTPS only
	// AllowInsecureHTTP lets a login-protected server run without HTTPS. The
	// password and the session then travel in plain text.
	AllowInsecureHTTP bool
	TrustProxy        bool // the real client address is the last X-Forwarded-For entry
	SessionTTL        time.Duration
	UploadLAN         bool   // phone upload server on the local network
	PhotoDir          string // training and test photos
	UploadAddr        string // phone upload listener, only open while switched on
	UploadTTL         time.Duration
	RoboflowURL       string // workspace API
	// Hosted detection API, or a self-hosted inference server. Deliberately not
	// editable from the app: whoever can change it receives the API key.
	RoboflowInferenceURL string
	RoboflowMinConf      float64
	RoboflowMaxIoU       float64 // overlap allowed between two boxes in a photo
	SeedDemo             bool
	Frames               int
	VerifyTimeout        time.Duration
	TrainTimeout         time.Duration
	Thresholds           verify.Thresholds
	Gate                 gate.Rules
}

func Load() Config {
	g := gate.DefaultRules()
	g.MinTrain = envInt("MIN_TRAIN_IMAGES", g.MinTrain)
	g.MinTest = envInt("MIN_TEST_IMAGES", g.MinTest)
	g.MinTrainSessions = envInt("MIN_TRAIN_SESSIONS", g.MinTrainSessions)
	return Config{
		Addr:                 env("ADDR", "127.0.0.1:8080"),
		DatabaseURL:          env("DATABASE_URL", "postgres:///ptbji"),
		VisionURL:            env("VISION_URL", "http://127.0.0.1:8090"),
		DataDir:              env("DATA_DIR", "../data"),
		WebDir:               env("WEB_DIR", "../web/dist"),
		AllowedHosts:         strings.Split(env("ALLOWED_HOSTS", "localhost,127.0.0.1"), ","),
		SupervisorPIN:        os.Getenv("SUPERVISOR_PIN"), // empty = override disabled
		AuthUser:             env("AUTH_USER", "admin"),
		AuthPassword:         os.Getenv("AUTH_PASSWORD"),
		RequireAuth:          os.Getenv("REQUIRE_AUTH") == "1",
		CookieSecure:         os.Getenv("COOKIE_SECURE") == "1",
		AllowInsecureHTTP:    os.Getenv("ALLOW_INSECURE_HTTP") == "1",
		TrustProxy:           os.Getenv("TRUST_PROXY") == "1",
		SessionTTL:           time.Duration(envInt("SESSION_HOURS", 12)) * time.Hour,
		UploadLAN:            os.Getenv("UPLOAD_LAN") != "0",
		PhotoDir:             env("PHOTO_DIR", "../foto"),
		UploadAddr:           env("UPLOAD_ADDR", "0.0.0.0:8091"),
		UploadTTL:            time.Duration(envInt("UPLOAD_TTL_MIN", 120)) * time.Minute,
		RoboflowURL:          env("ROBOFLOW_API_URL", "https://api.roboflow.com"),
		RoboflowInferenceURL: env("ROBOFLOW_INFERENCE_URL", "https://serverless.roboflow.com"),
		// Starting value, to be calibrated with real test photos.
		RoboflowMinConf: envFraction("ROBOFLOW_MIN_CONF", 0.70),
		// Raised from 0.15 after the first 20 test photos: boxes of tilted sticks
		// overlap by 0.22-0.37 without touching. The server already drops
		// duplicate boxes above 0.5.
		RoboflowMaxIoU: envFraction("ROBOFLOW_MAX_IOU", 0.40),
		SeedDemo:       os.Getenv("SEED_DEMO") == "1",
		Frames:         envInt("FRAMES", 3),
		VerifyTimeout:  time.Duration(envInt("VERIFY_TIMEOUT_MS", 5000)) * time.Millisecond,
		TrainTimeout:   time.Duration(envInt("TRAIN_TIMEOUT_MIN", 240)) * time.Minute,
		Thresholds:     verify.DefaultThresholds(),
		Gate:           g,
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil && n > 0 {
		return n
	}
	return fallback
}

func envFraction(key string, fallback float64) float64 {
	if n, err := strconv.ParseFloat(os.Getenv(key), 64); err == nil && n > 0 && n <= 1 {
		return n
	}
	return fallback
}

// Validate refuses settings that would leave a server open by mistake.
func (c Config) Validate() error {
	if c.RequireAuth && len(c.AuthPassword) < 10 {
		return errors.New("REQUIRE_AUTH=1 membutuhkan AUTH_PASSWORD minimal 10 karakter")
	}
	if c.RequireAuth && !c.CookieSecure && !c.AllowInsecureHTTP {
		return errors.New("REQUIRE_AUTH=1 membutuhkan COOKIE_SECURE=1 (aplikasi harus lewat HTTPS), atau ALLOW_INSECURE_HTTP=1 jika memang tanpa HTTPS")
	}
	if c.CookieSecure && c.AllowInsecureHTTP {
		return errors.New("COOKIE_SECURE=1 dan ALLOW_INSECURE_HTTP=1 tidak boleh bersamaan")
	}
	return nil
}
