package roboflow

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

var (
	ErrKey         = errKey
	ErrUnreachable = errUnreachable
	ErrModel       = errors.New("model tidak ditemukan, cek Model ID")
	ErrAnswer      = errAnswer
)

// Prediction is one detected object. X and Y are the centre of the box, in
// pixels of the image that was sent.
type Prediction struct {
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
	Confidence float64 `json:"confidence"` // 0 to 1
	Class      string  `json:"class"`
}

// Detect sends one photo to an object detection model ("project/version") on
// the hosted API or a self-hosted inference server at BaseURL.
//
// confidence is the lowest score to report, between 0 and 1.
func (c *Client) Detect(ctx context.Context, modelID string, image []byte, confidence float64) ([]Prediction, error) {
	project, version, ok := strings.Cut(modelID, "/")
	if !ok {
		return nil, ErrModel
	}
	query := url.Values{
		"confidence": {strconv.FormatFloat(confidence, 'f', 2, 64)},
		"overlap":    {"0.50"},
		"image_type": {"base64"},
	}
	target := c.BaseURL + "/" + url.PathEscape(project) + "/" + url.PathEscape(version) + "?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target,
		strings.NewReader(base64.StdEncoding.EncodeToString(image)))
	if err != nil {
		return nil, ErrUnreachable
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, ErrUnreachable
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return nil, ErrKey
	case res.StatusCode == http.StatusNotFound:
		return nil, ErrModel
	case res.StatusCode != http.StatusOK:
		return nil, errors.New("Roboflow menjawab " + res.Status)
	}
	var out struct {
		Predictions *[]Prediction `json:"predictions"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&out); err != nil || out.Predictions == nil {
		return nil, ErrAnswer
	}
	for _, p := range *out.Predictions {
		// A classification model answers without boxes; counting needs them.
		if p.Width <= 0 || p.Height <= 0 || p.Class == "" {
			return nil, ErrAnswer
		}
	}
	return *out.Predictions, nil
}
