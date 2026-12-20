package screens

import (
	"image"

	"golang.org/x/image/draw"
)

func (s *Screens) DrawDoorbell(frame image.Image) {
	frameBounds := frame.Bounds()
	side := min(frameBounds.Dx(), frameBounds.Dy())
	offset := image.Pt((frameBounds.Dx()-side)/2, (frameBounds.Dy()-side)/2)
	squareMin := frameBounds.Min.Add(offset)
	square := image.Rectangle{Min: squareMin, Max: squareMin.Add(image.Pt(side, side))}

	screen := s.image.Image()
	draw.ApproxBiLinear.Scale(screen, screen.Bounds(), frame, square, draw.Src, nil)
}
