package homeassistant

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// свой клиент без ретраев: зависший HA не должен держать цикл звонка дольше 2 секунд
	requestTimeout = 2 * time.Second
	snapshotWidth  = "128"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	token      string
}

func New(baseURL string, token string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: requestTimeout},
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,
	}
}

func (c *Client) CameraSnapshot(ctx context.Context, cameraEntityID string) (image.Image, error) {
	params := url.Values{}
	params.Add("width", snapshotWidth)
	snapshotURL := c.baseURL + "/api/camera_proxy/" + cameraEntityID + "?" + params.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, snapshotURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create snapshot request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.token)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("failed to request camera snapshot: %w", err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected camera snapshot status code: %d", response.StatusCode)
	}

	snapshot, _, err := image.Decode(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to decode camera snapshot: %w", err)
	}

	return snapshot, nil
}
