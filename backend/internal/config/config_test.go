package config

import "testing"

func TestValidate(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		ok   bool
	}{
		{"local, no login", Config{}, true},
		{"local, login", Config{AuthPassword: "short"}, true},
		{"required, no password", Config{RequireAuth: true, CookieSecure: true}, false},
		{"required, short password", Config{RequireAuth: true, CookieSecure: true, AuthPassword: "123456789"}, false},
		{"required, no https cookie", Config{RequireAuth: true, AuthPassword: "0123456789"}, false},
		{"required, fine", Config{RequireAuth: true, CookieSecure: true, AuthPassword: "0123456789"}, true},
	}
	for _, c := range cases {
		if err := c.cfg.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
