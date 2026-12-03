package roboflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

var (
	ErrProject = errors.New("project tidak ditemukan di workspace ini")
	ErrBusy    = errors.New("Roboflow membatasi kecepatan, coba lagi sebentar")
)

// Upload adds one photo to the dataset of a project. split is "train", "valid"
// or "test". duplicate is true when Roboflow already had this image.
//
// The request follows Roboflow's own Python SDK (adapters/rfapi.py), with the
// key in a header instead of the URL.
func (c *Client) Upload(ctx context.Context, project, name, split, batch string, image []byte) (duplicate bool, err error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	file, err := form.CreateFormFile("file", name)
	if err != nil {
		return false, err
	}
	if _, err := file.Write(image); err != nil {
		return false, err
	}
	if err := errors.Join(form.WriteField("name", name), form.WriteField("split", split), form.Close()); err != nil {
		return false, err
	}
	target := c.BaseURL + "/dataset/" + url.PathEscape(project) + "/upload?" + url.Values{"batch": {batch}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, &body)
	if err != nil {
		return false, ErrUnreachable
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := c.HTTP.Do(req)
	if err != nil {
		return false, ErrUnreachable
	}
	defer res.Body.Close()

	var answer struct {
		Success   bool   `json:"success"`
		Duplicate bool   `json:"duplicate"`
		Message   string `json:"message"`
		Error     struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&answer)
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return false, ErrKey
	case res.StatusCode == http.StatusNotFound:
		return false, ErrProject
	case res.StatusCode == http.StatusTooManyRequests:
		return false, ErrBusy
	case res.StatusCode == http.StatusOK && decodeErr == nil && (answer.Success || answer.Duplicate):
		return answer.Duplicate, nil
	}
	reason := answer.Error.Message
	if reason == "" {
		reason = answer.Message
	}
	if reason == "" {
		reason = res.Status
	}
	// Roboflow's words, shortened. The key is never echoed back to the user.
	reason = strings.ReplaceAll(reason, c.Key, "***")
	if len(reason) > 200 {
		reason = reason[:200]
	}
	return false, errors.New("Roboflow menolak foto: " + reason)
}
