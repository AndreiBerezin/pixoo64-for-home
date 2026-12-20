package homeassistant

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func encodeTestJpeg(t *testing.T, width int, height int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, img, nil)
	require.NoError(t, err)
	return buf.Bytes()
}

func TestClient_CameraSnapshot(t *testing.T) {
	jpegBytes := encodeTestJpeg(t, 160, 90)

	snapshotServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isAuthorized := r.URL.Path == "/api/camera_proxy/camera.door" && r.URL.Query().Get("width") == "128" && r.Header.Get("Authorization") == "Bearer tok"
		if !isAuthorized {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write(jpegBytes)
	}))
	defer snapshotServer.Close()

	t.Run("returns decoded jpeg", func(t *testing.T) {
		client := New(snapshotServer.URL, "tok")
		img, err := client.CameraSnapshot(context.Background(), "camera.door")
		require.NoError(t, err)
		assert.Equal(t, 160, img.Bounds().Dx())
		assert.Equal(t, 90, img.Bounds().Dy())
	})

	t.Run("trailing slash in base url", func(t *testing.T) {
		client := New(snapshotServer.URL+"/", "tok")
		_, err := client.CameraSnapshot(context.Background(), "camera.door")
		assert.NoError(t, err)
	})

	t.Run("returns error on non-200", func(t *testing.T) {
		client := New(snapshotServer.URL, "wrong")
		_, err := client.CameraSnapshot(context.Background(), "camera.door")
		assert.Error(t, err)
	})

	t.Run("returns error on non-image body", func(t *testing.T) {
		htmlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("<html>oops</html>"))
		}))
		defer htmlServer.Close()

		client := New(htmlServer.URL, "tok")
		_, err := client.CameraSnapshot(context.Background(), "camera.door")
		assert.Error(t, err)
	})
}

func TestClient_CameraSnapshot_Timeout(t *testing.T) {
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	}))
	defer slowServer.Close()

	client := New(slowServer.URL, "tok")
	start := time.Now()
	_, err := client.CameraSnapshot(context.Background(), "camera.door")
	elapsed := time.Since(start)
	assert.Error(t, err)
	assert.Greater(t, elapsed, 7*time.Second)
	assert.Less(t, elapsed, 9*time.Second)
}
