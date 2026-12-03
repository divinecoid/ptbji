// Package roboflow checks the connection to a Roboflow workspace. It only
// reads: nothing from this application is uploaded.
//
// The key travels in the Authorization header, never in the URL, so it cannot
// end up in logs or error messages.
package roboflow

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type Client struct {
	BaseURL string
	Key     string
	HTTP    *http.Client
}

func New(baseURL, key string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), Key: strings.TrimSpace(key), HTTP: &http.Client{}}
}

type Project struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Images int    `json:"images"`
}

type Status struct {
	Configured bool      `json:"configured"` // an API key is set
	Connected  bool      `json:"connected"`  // Roboflow accepted it
	Workspace  string    `json:"workspace"`
	Projects   []Project `json:"projects"`
	Error      string    `json:"error"`
}

var (
	errKey         = errors.New("API key ditolak Roboflow, cek ROBOFLOW_API_KEY")
	errUnreachable = errors.New("Roboflow tidak bisa dihubungi, cek koneksi internet")
	errAnswer      = errors.New("jawaban Roboflow tidak dikenali")
)

// Check verifies the key and lists the projects of its workspace. Connected
// stays true if only the project list fails.
func (c *Client) Check(ctx context.Context) Status {
	s := Status{Configured: c.Key != "", Projects: []Project{}}
	if !s.Configured {
		return s
	}
	var root struct {
		Workspace string `json:"workspace"`
	}
	if err := c.get(ctx, "/", &root); err != nil {
		s.Error = err.Error()
		return s
	}
	// Without a usable key the root answers 200 with no workspace.
	if root.Workspace == "" {
		s.Error = errKey.Error()
		return s
	}
	s.Connected, s.Workspace = true, root.Workspace

	var list struct {
		Workspace struct {
			Projects []Project `json:"projects"`
		} `json:"workspace"`
	}
	if err := c.get(ctx, "/"+url.PathEscape(root.Workspace), &list); err != nil {
		s.Error = "daftar project gagal dibaca: " + err.Error()
		return s
	}
	if list.Workspace.Projects != nil {
		s.Projects = list.Workspace.Projects
	}
	return s
}

// get returns only fixed messages, so no detail of the request can leak.
func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return errUnreachable
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return errUnreachable
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return errKey
	case res.StatusCode == http.StatusTooManyRequests:
		return errors.New("terlalu banyak percobaan, tunggu sebentar")
	case res.StatusCode != http.StatusOK:
		return errors.New("Roboflow menjawab " + res.Status)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(out); err != nil {
		return errAnswer
	}
	return nil
}
