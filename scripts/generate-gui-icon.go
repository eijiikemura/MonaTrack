//go:build ignore

// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
// Generates the original geometric MonaTrack icon using only the Go stdlib.
package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

type point struct{ x, y float64 }

func inside(x, y float64, points []point) bool {
	result := false
	j := len(points) - 1
	for i := range points {
		a, b := points[i], points[j]
		if (a.y > y) != (b.y > y) && x < (b.x-a.x)*(y-a.y)/(b.y-a.y)+a.x {
			result = !result
		}
		j = i
	}
	return result
}
func main() {
	if len(os.Args) != 2 {
		panic("usage: go run scripts/generate-gui-icon.go <output.png>")
	}
	outer := []point{{256, 76}, {394, 132}, {382, 286}, {335, 370}, {256, 430}, {177, 370}, {130, 286}, {118, 132}}
	inner := []point{{256, 101}, {370, 148}, {358, 280}, {318, 352}, {256, 402}, {194, 352}, {154, 280}, {142, 148}}
	monogram := []point{{188, 205}, {217, 205}, {256, 254}, {295, 205}, {324, 205}, {324, 315}, {297, 315}, {297, 249}, {256, 299}, {215, 249}, {215, 315}, {188, 315}}
	img := image.NewNRGBA(image.Rect(0, 0, 512, 512))
	bg := color.NRGBA{21, 37, 59, 255}
	green := color.NRGBA{113, 219, 188, 255}
	for y := 0; y < 512; y++ {
		for x := 0; x < 512; x++ {
			var sum [4]int
			for sy := 0; sy < 2; sy++ {
				for sx := 0; sx < 2; sx++ {
					px, py := float64(x)+float64(sx)/2, float64(y)+float64(sy)/2
					dx, dy := 0.0, 0.0
					if px < 96 {
						dx = 96 - px
					} else if px > 416 {
						dx = px - 416
					}
					if py < 96 {
						dy = 96 - py
					} else if py > 416 {
						dy = py - 416
					}
					c := bg
					if dx*dx+dy*dy > 96*96 {
						c = color.NRGBA{}
					} else if inside(px, py, outer) && !inside(px, py, inner) || inside(px, py, monogram) {
						c = green
					}
					sum[0] += int(c.R)
					sum[1] += int(c.G)
					sum[2] += int(c.B)
					sum[3] += int(c.A)
				}
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(sum[0] / 4), uint8(sum[1] / 4), uint8(sum[2] / 4), uint8(sum[3] / 4)})
		}
	}
	f, err := os.Create(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err = png.Encode(f, img); err != nil {
		panic(err)
	}
}
