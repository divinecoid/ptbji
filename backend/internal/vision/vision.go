// Package vision defines the contract with the Python vision service and its HTTP client.
package vision

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Detection is one package found in one frame.
type Detection struct {
	Box       [4]float64 `json:"box"` // x1, y1, x2, y2 in image pixels
	DetConf   float64    `json:"det_conf"`
	SKU       string     `json:"sku"`
	ClsConf   float64    `json:"cls_conf"`
	ClsMargin float64    `json:"cls_margin"`
	Clipped   bool       `json:"clipped"`
}

// Frame is one captured photo and everything detected in it.
type Frame struct {
	ImagePath   string      `json:"image_path"`
	Width       int         `json:"width"`
	Height      int         `json:"height"`
	QualityOK   bool        `json:"quality_ok"`
	QualityNote string      `json:"quality_note"`
	Detections  []Detection `json:"detections"`
}

// InferRequest deliberately carries no order data: the model must never see
// what it is expected to find.
type InferRequest struct {
	VerificationID    int64  `json:"verification_id"`
	StationID         int64  `json:"station_id"`
	Frames            int    `json:"frames"`
	ClassifierVersion string `json:"classifier_version"`
}

type InferResponse struct {
	VerificationID    int64   `json:"verification_id"`
	DetectorVersion   string  `json:"detector_version"`
	ClassifierVersion string  `json:"classifier_version"`
	Frames            []Frame `json:"frames"`
}

type CaptureRequest struct {
	SessionID int64  `json:"session_id"`
	SKU       string `json:"sku"`
}

type Crop struct {
	ImagePath  string `json:"image_path"`
	SuspectSKU string `json:"suspect_sku"` // set when the crop looks like another SKU
}

type CaptureResponse struct {
	Crops []Crop `json:"crops"`
}

type TrainImage struct {
	SKU  string `json:"sku"`
	Path string `json:"path"`
}

type TrainRequest struct {
	Version         string       `json:"version"`
	SKUs            []string     `json:"skus"`
	BaselineVersion string       `json:"baseline_version"`
	BaselineSKUs    []string     `json:"baseline_skus"`
	Train           []TrainImage `json:"train"`
	Test            []TrainImage `json:"test"`
	Simulate        string       `json:"simulate,omitempty"` // mock only: "good" or "bad"
}

type SKUMetric struct {
	Accuracy float64 `json:"accuracy"`
	Samples  int     `json:"samples"`
}

type Confusion struct {
	Actual    string `json:"actual"`
	Predicted string `json:"predicted"`
	Count     int    `json:"count"`
}

type Evaluation struct {
	PerSKU     map[string]SKUMetric `json:"per_sku"`
	Confusions []Confusion          `json:"confusions"`
}

// TrainResponse holds the candidate and the currently active model, both
// evaluated on the same test images.
type TrainResponse struct {
	FilePath  string     `json:"file_path"`
	Candidate Evaluation `json:"candidate"`
	Baseline  Evaluation `json:"baseline"`
}

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func New(baseURL string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), HTTP: &http.Client{}}
}

// Error is a non-2xx answer from the vision service.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("vision service %d: %s", e.Status, e.Message) }

// Do sends body (if any) as JSON and decodes the answer into out.
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		var msg struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&msg)
		return &Error{Status: res.StatusCode, Message: msg.Error}
	}
	return json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(out)
}
