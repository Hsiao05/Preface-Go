package uiapp

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// BuildTrayIconPNG renders a crisp 64x64 tray/menu-bar PNG from the 256x256 blue-and-white app icon.
// Supported styles:
//   - "color": original blue (#0F6CBD) squircle with white bars
//   - "black": white bars knocked out to transparent alpha, blue body recolored to pure black (#000000)
//   - "white": white bars knocked out to transparent alpha, blue body recolored to pure white (#FFFFFF)
func BuildTrayIconPNG(srcPNG []byte, style string) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(srcPNG))
	if err != nil {
		return srcPNG, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return srcPNG, nil
	}

	// Step 1: produce full-resolution styled RGBA (preserving exact anti-aliased edges)
	full := image.NewNRGBA(image.Rect(0, 0, w, h))
	mono := style == "black" || style == "white" || style == "auto"
	var tgtR, tgtG, tgtB uint8
	if style == "white" {
		tgtR, tgtG, tgtB = 255, 255, 255
	}

	// Base Fluent blue is (15, 108, 189); white bars are (255, 255, 255).
	const baseR = 15.0
	const spanR = 255.0 - baseR

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			if !mono {
				full.SetNRGBA(x, y, c)
				continue
			}
			if c.A == 0 {
				continue
			}
			// Recover exact linear blend fraction t of the white bar (0 = pure blue, 1 = pure white).
			t := (float64(c.R) - baseR) / spanR
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
			keep := 1.0 - t
			outA := uint8(float64(c.A)*keep + 0.5)
			if outA == 0 {
				continue
			}
			full.SetNRGBA(x, y, color.NRGBA{R: tgtR, G: tgtG, B: tgtB, A: outA})
		}
	}

	// Step 2: box-filter downsample to 64x64 for crisp HiDPI / Retina menu-bar & tray icons
	dstSize := 64
	if w <= dstSize && h <= dstSize {
		var buf bytes.Buffer
		if err := png.Encode(&buf, full); err != nil {
			return srcPNG, err
		}
		return buf.Bytes(), nil
	}

	dst := image.NewNRGBA(image.Rect(0, 0, dstSize, dstSize))
	for dy := 0; dy < dstSize; dy++ {
		y0 := dy * h / dstSize
		y1 := (dy + 1) * h / dstSize
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for dx := 0; dx < dstSize; dx++ {
			x0 := dx * w / dstSize
			x1 := (dx + 1) * w / dstSize
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var sumR, sumG, sumB, sumA float64
			var count float64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					p := full.NRGBAAt(sx, sy)
					af := float64(p.A)
					sumR += float64(p.R) * af
					sumG += float64(p.G) * af
					sumB += float64(p.B) * af
					sumA += af
					count++
				}
			}
			if sumA <= 0 || count <= 0 {
				continue
			}
			outA := uint8(sumA/count + 0.5)
			if outA == 0 {
				continue
			}
			dst.SetNRGBA(dx, dy, color.NRGBA{
				R: uint8(sumR/sumA + 0.5),
				G: uint8(sumG/sumA + 0.5),
				B: uint8(sumB/sumA + 0.5),
				A: outA,
			})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return srcPNG, err
	}
	return buf.Bytes(), nil
}
