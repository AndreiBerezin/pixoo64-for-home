package doorbell

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AndreiBerezin/pixoo64/internal/homeassistant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type callStep struct {
	isStop bool
	camera string
	at     time.Duration
}

func TestDoorbell_ActiveCamera(t *testing.T) {
	t0 := time.Date(2026, 12, 20, 12, 0, 0, 0, time.Local)

	tests := map[string]struct {
		steps      []callStep
		checkAt    time.Duration
		wantCamera string
		wantActive bool
	}{
		"inactive by default": {
			checkAt: 0,
		},
		"active right after ring": {
			steps:      []callStep{{camera: "camera.door"}},
			checkAt:    10 * time.Second,
			wantCamera: "camera.door",
			wantActive: true,
		},
		"still active before 60s": {
			steps:      []callStep{{camera: "camera.door"}},
			checkAt:    59 * time.Second,
			wantCamera: "camera.door",
			wantActive: true,
		},
		"expires after 60s": {
			steps:   []callStep{{camera: "camera.door"}},
			checkAt: 60 * time.Second,
		},
		"second ring extends window": {
			steps:      []callStep{{camera: "camera.door"}, {camera: "camera.door", at: 40 * time.Second}},
			checkAt:    80 * time.Second,
			wantCamera: "camera.door",
			wantActive: true,
		},
		"stop ends call": {
			steps:   []callStep{{camera: "camera.door"}, {isStop: true}},
			checkAt: 1 * time.Second,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			doorbell := New(homeassistant.New("", ""))
			for _, step := range tt.steps {
				if step.isStop {
					doorbell.Stop()
					continue
				}
				doorbell.Start(step.camera, t0.Add(step.at))
			}

			camera, isActive := doorbell.ActiveCamera(t0.Add(tt.checkAt))
			assert.Equal(t, tt.wantCamera, camera)
			assert.Equal(t, tt.wantActive, isActive)
		})
	}
}

func TestDoorbell_Start_WithoutClient(t *testing.T) {
	t0 := time.Date(2026, 12, 20, 12, 0, 0, 0, time.Local)
	doorbell := New(nil)
	doorbell.Start("camera.door", t0)
	_, isActive := doorbell.ActiveCamera(t0)
	assert.False(t, isActive)
}

func TestDoorbell_FetchFrame(t *testing.T) {
	var jpegBuf bytes.Buffer
	err := jpeg.Encode(&jpegBuf, image.NewRGBA(image.Rect(0, 0, 160, 90)), nil)
	require.NoError(t, err)
	var isHAUp atomic.Bool
	haServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isHAUp.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(jpegBuf.Bytes())
	}))
	defer haServer.Close()

	t0 := time.Date(2026, 12, 20, 12, 0, 0, 0, time.Local)

	t.Run("returns nil when ha fails and no frame yet", func(t *testing.T) {
		isHAUp.Store(false)
		doorbell := New(homeassistant.New(haServer.URL, "tok"))
		doorbell.Start("camera.door", t0)
		frame, err := doorbell.FetchFrame(context.Background(), "camera.door")
		assert.Error(t, err)
		assert.Nil(t, frame)
	})

	t.Run("stop drops frame", func(t *testing.T) {
		isHAUp.Store(true)
		doorbell := New(homeassistant.New(haServer.URL, "tok"))
		doorbell.Start("camera.door", t0)
		freshFrame, err := doorbell.FetchFrame(context.Background(), "camera.door")
		require.NoError(t, err)
		require.NotNil(t, freshFrame)
		doorbell.Stop()
		doorbell.Start("camera.door", t0.Add(time.Second))

		isHAUp.Store(false)
		frame, err := doorbell.FetchFrame(context.Background(), "camera.door")
		assert.Error(t, err)
		assert.Nil(t, frame)
	})

	t.Run("expiry drops frame", func(t *testing.T) {
		isHAUp.Store(true)
		doorbell := New(homeassistant.New(haServer.URL, "tok"))
		doorbell.Start("camera.door", t0)
		freshFrame, err := doorbell.FetchFrame(context.Background(), "camera.door")
		require.NoError(t, err)
		require.NotNil(t, freshFrame)
		_, _ = doorbell.ActiveCamera(t0.Add(Timeout))
		doorbell.Start("camera.door", t0.Add(Timeout+time.Second))

		isHAUp.Store(false)
		frame, err := doorbell.FetchFrame(context.Background(), "camera.door")
		assert.Error(t, err)
		assert.Nil(t, frame)
	})

	t.Run("frame fetched after stop is not kept for next call", func(t *testing.T) {
		isHAUp.Store(true)
		doorbell := New(homeassistant.New(haServer.URL, "tok"))
		doorbell.Start("camera.door", t0)
		doorbell.Stop()
		_, err := doorbell.FetchFrame(context.Background(), "camera.door")
		require.NoError(t, err)

		isHAUp.Store(false)
		doorbell.Start("camera.door", t0.Add(time.Second))
		frame, err := doorbell.FetchFrame(context.Background(), "camera.door")
		assert.Error(t, err)
		assert.Nil(t, frame)
	})

	t.Run("returns fresh frame and keeps it on second ring when ha fails", func(t *testing.T) {
		isHAUp.Store(true)
		doorbell := New(homeassistant.New(haServer.URL, "tok"))
		doorbell.Start("camera.door", t0)
		freshFrame, err := doorbell.FetchFrame(context.Background(), "camera.door")
		require.NoError(t, err)
		require.NotNil(t, freshFrame)
		assert.Equal(t, 160, freshFrame.Bounds().Dx())

		isHAUp.Store(false)
		doorbell.Start("camera.door", t0.Add(time.Second))
		frame, err := doorbell.FetchFrame(context.Background(), "camera.door")
		assert.Error(t, err)
		assert.Equal(t, freshFrame, frame)
	})
}
