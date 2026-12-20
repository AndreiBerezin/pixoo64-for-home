package doorbell

import (
	"context"
	"fmt"
	"image"
	"sync"
	"time"

	"github.com/AndreiBerezin/pixoo64/internal/homeassistant"
)

const Timeout = 60 * time.Second

type Doorbell struct {
	sync.Mutex
	haClient  *homeassistant.Client
	camera    string
	ringAt    time.Time
	lastFrame image.Image
}

func New(haClient *homeassistant.Client) *Doorbell {
	return &Doorbell{haClient: haClient}
}

func (d *Doorbell) Start(camera string, now time.Time) {
	if d.haClient == nil {
		return
	}

	d.Lock()
	defer d.Unlock()

	d.camera = camera
	d.ringAt = now
}

func (d *Doorbell) Stop() {
	d.Lock()
	defer d.Unlock()

	d.reset()
}

func (d *Doorbell) ActiveCamera(now time.Time) (string, bool) {
	d.Lock()
	defer d.Unlock()

	if d.camera == "" {
		return "", false
	}
	if now.Sub(d.ringAt) >= Timeout {
		d.reset()
		return "", false
	}

	return d.camera, true
}

func (d *Doorbell) FetchFrame(ctx context.Context, camera string) (image.Image, error) {
	snapshot, err := d.haClient.CameraSnapshot(ctx, camera)

	d.Lock()
	defer d.Unlock()

	if err != nil {
		return d.lastFrame, fmt.Errorf("failed to get camera snapshot: %w", err)
	}
	if d.camera != "" {
		d.lastFrame = snapshot
	}

	return snapshot, nil
}

func (d *Doorbell) reset() {
	d.camera = ""
	d.lastFrame = nil
}
