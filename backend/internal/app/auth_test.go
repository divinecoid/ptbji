package app

import (
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"ptbji/internal/config"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		trust  bool
		header string
		want   string
	}{
		{true, "9.9.9.9", "9.9.9.9"},
		{true, "1.1.1.1, 9.9.9.9", "9.9.9.9"},
		{true, "1.1.1.1,9.9.9.9", "9.9.9.9"},
		{true, "", "0.0.0.0"},                  // no header: the connection address
		{false, "1.1.1.1, 9.9.9.9", "0.0.0.0"}, // not behind a proxy: the header is ignored
	}
	for _, tc := range cases {
		a := &App{cfg: config.Config{TrustProxy: tc.trust}}
		f := fiber.New()
		f.Get("/", func(c *fiber.Ctx) error { return c.SendString(a.clientIP(c)) })
		req := httptest.NewRequest("GET", "/", nil)
		if tc.header != "" {
			req.Header.Set("X-Forwarded-For", tc.header)
		}
		res, err := f.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(res.Body)
		if string(got) != tc.want {
			t.Errorf("trust=%v header=%q: got %q, want %q", tc.trust, tc.header, got, tc.want)
		}
	}
}

func TestLoginLimiter(t *testing.T) {
	l := loginLimiter{perIP: map[string][]time.Time{}}
	now := time.Now()
	for range failPerIP - 1 {
		l.fail("a", now)
	}
	if l.blocked("a", now) {
		t.Fatal("blocked too early")
	}
	l.fail("a", now)
	if !l.blocked("a", now) {
		t.Fatal("must be blocked after the limit")
	}
	if l.blocked("b", now) {
		t.Fatal("another address must not be blocked")
	}
	if l.blocked("a", now.Add(failWindow+time.Second)) {
		t.Fatal("the block must end after the window")
	}
}
