package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

const canvasSize = 1024

var (
	teal  = color.NRGBA{R: 15, G: 118, B: 110, A: 255}
	white = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
)

func main() {
	logo := image.NewNRGBA(image.Rect(0, 0, canvasSize, canvasSize))

	// 使用几何图形绘制，保证 16px 托盘图标和高分辨率应用图标保持一致。
	paint(logo, teal, roundedRect(48, 48, 976, 976, 184))
	paint(logo, white, roundedRect(264, 212, 444, 812, 32))
	paint(logo, white, circle(564, 416, 200))
	paint(logo, white, circle(564, 644, 200))
	paint(logo, teal, circle(564, 416, 86))
	paint(logo, teal, circle(564, 644, 86))

	var output bytes.Buffer
	if err := png.Encode(&output, logo); err != nil {
		log.Fatal(err)
	}

	for _, name := range []string{
		"build/appicon.png",
		"internal/desktop/assets/boss-ai.png",
	} {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(name, output.Bytes(), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

type shape func(x, y float64) bool

func roundedRect(left, top, right, bottom, radius float64) shape {
	return func(x, y float64) bool {
		if x < left || x > right || y < top || y > bottom {
			return false
		}
		cx := math.Max(left+radius, math.Min(x, right-radius))
		cy := math.Max(top+radius, math.Min(y, bottom-radius))
		dx, dy := x-cx, y-cy
		return dx*dx+dy*dy <= radius*radius
	}
}

func circle(cx, cy, radius float64) shape {
	return func(x, y float64) bool {
		dx, dy := x-cx, y-cy
		return dx*dx+dy*dy <= radius*radius
	}
}

func paint(target *image.NRGBA, fill color.NRGBA, contains shape) {
	const samples = 4
	const sampleCount = samples * samples

	for y := target.Bounds().Min.Y; y < target.Bounds().Max.Y; y++ {
		for x := target.Bounds().Min.X; x < target.Bounds().Max.X; x++ {
			covered := 0
			for sy := 0; sy < samples; sy++ {
				for sx := 0; sx < samples; sx++ {
					px := float64(x) + (float64(sx)+0.5)/samples
					py := float64(y) + (float64(sy)+0.5)/samples
					if contains(px, py) {
						covered++
					}
				}
			}
			if covered == 0 {
				continue
			}
			blend(target, x, y, fill, uint8(covered*255/sampleCount))
		}
	}
}

func blend(target *image.NRGBA, x, y int, fill color.NRGBA, coverage uint8) {
	dst := target.NRGBAAt(x, y)
	a := uint32(coverage)
	inv := uint32(255 - coverage)
	target.SetNRGBA(x, y, color.NRGBA{
		R: uint8((uint32(fill.R)*a + uint32(dst.R)*inv) / 255),
		G: uint8((uint32(fill.G)*a + uint32(dst.G)*inv) / 255),
		B: uint8((uint32(fill.B)*a + uint32(dst.B)*inv) / 255),
		A: uint8(a + uint32(dst.A)*inv/255),
	})
}
