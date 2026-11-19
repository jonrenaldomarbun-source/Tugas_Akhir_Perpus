package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

func createSolidPNG(filename string, w, h int, c color.RGBA) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Border
			if x < 4 || x >= w-4 || y < 4 || y >= h-4 {
				img.Set(x, y, color.RGBA{212, 175, 55, 255}) // gold border
			} else {
				img.Set(x, y, c)
			}
		}
	}
	_ = os.MkdirAll(filepath.Dir(filename), 0755)
	f, _ := os.Create(filename)
	defer f.Close()
	_ = png.Encode(f, img)
}

func main() {
	// 1. Logo BPK (Maroon 87,0,0)
	createSolidPNG("web/static/images/logo-bpk.png", 180, 180, color.RGBA{87, 0, 0, 255})
	// 2. Logo LION (Maroon 128,0,0)
	createSolidPNG("web/static/images/logo-lion.png", 160, 160, color.RGBA{128, 0, 0, 255})
	// 3. Default Book Cover
	createSolidPNG("web/static/images/default-book.png", 120, 160, color.RGBA{45, 55, 72, 255})
}

