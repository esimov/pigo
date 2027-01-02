package pigo_test

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"os"
	"path/filepath"
	"testing"

	pigo "github.com/esimov/pigo/pkg"
	"github.com/stretchr/testify/assert"
)

func TestGetImage(t *testing.T) {
	path := filepath.Join("../testdata", "test.png")
	_, err := os.ReadFile(path)
	assert.NoError(t, err)
}

func TestRgbToGrayscale(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	for i := 0; i < img.Bounds().Dx(); i++ {
		for j := 0; j < img.Bounds().Dy(); j++ {
			img.Set(i, j, color.RGBA{177, 177, 177, 255})
		}
	}

	for i := 0; i < img.Bounds().Dx(); i++ {
		for j := 0; j < img.Bounds().Dy(); j++ {
			r, g, b, _ := img.At(i, j).RGBA()
			r, g, b = r>>8, g>>8, b>>8
			assert.Equal(t, r, g)
			assert.Equal(t, r, b)
		}
	}
}

func TestConvertSubImage(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 5, 5))
	src.SetNRGBA(1, 2, color.NRGBA{R: 255, A: 255})
	src.SetNRGBA(2, 2, color.NRGBA{G: 255, A: 255})
	src.SetNRGBA(1, 3, color.NRGBA{B: 255, A: 255})
	src.SetNRGBA(2, 3, color.NRGBA{R: 180})
	crop := src.SubImage(image.Rect(1, 2, 3, 4)).(*image.NRGBA)

	dst := pigo.ImgToNRGBA(crop)
	assert.Equal(t, image.Rect(0, 0, 2, 2), dst.Bounds())
	assert.Equal(t, []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 180, 0, 0, 0,
	}, dst.Pix)
	// The integer conversion uses raw (non-premultiplied) RGB and ignores alpha.
	assert.Equal(t, []byte{76, 149, 29, 53}, pigo.RgbToGrayscale(crop))
}

func TestRgbToGrayscaleLayouts(t *testing.T) {
	positive := makeNRGBAImage(image.Rect(0, 0, 5, 5), palette.Plan9)
	negative := makeNRGBAImage(image.Rect(-4, -3, 3, 4), palette.Plan9)
	zeroOriginCrop := positive.SubImage(image.Rect(0, 0, 2, 2)).(*image.NRGBA)

	cases := []struct {
		name string
		img  *image.NRGBA
	}{
		{"compact", positive},
		{"zero-origin padded", zeroOriginCrop},
		{"normalized zero-origin padded", pigo.ImgToNRGBA(zeroOriginCrop)},
		{"nonzero-origin crop", positive.SubImage(image.Rect(1, 2, 3, 4)).(*image.NRGBA)},
		{"negative-origin crop", negative.SubImage(image.Rect(-3, -2, -1, 1)).(*image.NRGBA)},
		{"nonzero-origin compact", makeNRGBAImage(image.Rect(1, 1, 3, 3), palette.Plan9)},
		{"negative-origin compact", makeNRGBAImage(image.Rect(-2, -3, 0, -1), palette.Plan9)},
		{"empty width", image.NewNRGBA(image.Rect(5, 7, 5, 10))},
		{"empty height", image.NewNRGBA(image.Rect(4, 6, 7, 6))},
		{"empty subimage", positive.SubImage(image.Rect(8, 8, 9, 9)).(*image.NRGBA)},
		{"last column", positive.SubImage(image.Rect(4, 0, 5, 5)).(*image.NRGBA)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bounds := tc.img.Bounds()
			want := make([]uint8, 0, bounds.Dx()*bounds.Dy())
			compact := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					c := tc.img.NRGBAAt(x, y)
					want = append(want, uint8((299*uint32(c.R)+587*uint32(c.G)+114*uint32(c.B))/1000))
					compact.SetNRGBA(x-bounds.Min.X, y-bounds.Min.Y, c)
				}
			}
			original := append([]uint8{}, tc.img.Pix...)
			assert.Equal(t, want, pigo.RgbToGrayscale(tc.img))
			assert.Equal(t, want, pigo.RgbToGrayscale(compact))
			assert.Equal(t, original, append([]uint8{}, tc.img.Pix...))
		})
	}
}

func TestImgToNRGBA(t *testing.T) {
	rect := image.Rect(-1, -1, 15, 15)
	colors := palette.Plan9

	testCases := []struct {
		name string
		img  image.Image
	}{
		{"NRGBA", makeNRGBAImage(rect, colors)},
		{"YCbCr-444", makeYCbCrImage(rect, colors, image.YCbCrSubsampleRatio444)},
		{"YCbCr-422", makeYCbCrImage(rect, colors, image.YCbCrSubsampleRatio422)},
		{"YCbCr-420", makeYCbCrImage(rect, colors, image.YCbCrSubsampleRatio420)},
		{"YCbCr-440", makeYCbCrImage(rect, colors, image.YCbCrSubsampleRatio440)},
		{"YCbCr-410", makeYCbCrImage(rect, colors, image.YCbCrSubsampleRatio410)},
		{"YCbCr-411", makeYCbCrImage(rect, colors, image.YCbCrSubsampleRatio411)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.img.Bounds()

			for y := r.Min.Y; y < r.Max.Y; y++ {
				buf := make([]byte, r.Dx()*4)
				scan(tc.img, 0, y-r.Min.Y, r.Dx(), y+1-r.Min.Y, buf)
				assert.True(t, compareBytes(buf, readRow(tc.img, y), 1), "scan horizontal line y=%d", y)
			}

			for x := r.Min.X; x < r.Max.X; x++ {
				buf := make([]byte, r.Dy()*4)
				scan(tc.img, x-r.Min.X, 0, x+1-r.Min.X, r.Dy(), buf)
				assert.True(t, compareBytes(buf, readColumn(tc.img, x), 1), "scan vertical line x=%d", x)
			}
		})
	}
}

func scan(img image.Image, x1, y1, x2, y2 int, dst []uint8) {
	switch img := img.(type) {
	case *image.NRGBA:
		size := (x2 - x1) * 4
		j := 0
		i := y1*img.Stride + x1*4
		for y := y1; y < y2; y++ {
			copy(dst[j:j+size], img.Pix[i:i+size])
			j += size
			i += img.Stride
		}
	case *image.YCbCr:
		j := 0
		x1 += img.Rect.Min.X
		x2 += img.Rect.Min.X
		y1 += img.Rect.Min.Y
		y2 += img.Rect.Min.Y
		for y := y1; y < y2; y++ {
			iy := (y-img.Rect.Min.Y)*img.YStride + (x1 - img.Rect.Min.X)
			for x := x1; x < x2; x++ {
				var ic int
				switch img.SubsampleRatio {
				case image.YCbCrSubsampleRatio444:
					ic = (y-img.Rect.Min.Y)*img.CStride + (x - img.Rect.Min.X)
				case image.YCbCrSubsampleRatio422:
					ic = (y-img.Rect.Min.Y)*img.CStride + (x/2 - img.Rect.Min.X/2)
				case image.YCbCrSubsampleRatio420:
					ic = (y/2-img.Rect.Min.Y/2)*img.CStride + (x/2 - img.Rect.Min.X/2)
				case image.YCbCrSubsampleRatio440:
					ic = (y/2-img.Rect.Min.Y/2)*img.CStride + (x - img.Rect.Min.X)
				default:
					ic = img.COffset(x, y)
				}

				yy := int(img.Y[iy])
				cb := int(img.Cb[ic]) - 128
				cr := int(img.Cr[ic]) - 128

				r := (yy<<16 + 91881*cr + 1<<15) >> 16
				if r > 0xff {
					r = 0xff
				} else if r < 0 {
					r = 0
				}

				g := (yy<<16 - 22554*cb - 46802*cr + 1<<15) >> 16
				if g > 0xff {
					g = 0xff
				} else if g < 0 {
					g = 0
				}

				b := (yy<<16 + 116130*cb + 1<<15) >> 16
				if b > 0xff {
					b = 0xff
				} else if b < 0 {
					b = 0
				}

				dst[j+0] = uint8(r)
				dst[j+1] = uint8(g)
				dst[j+2] = uint8(b)
				dst[j+3] = 0xff

				iy++
				j += 4
			}
		}
	}
}

func makeYCbCrImage(rect image.Rectangle, colors []color.Color, sr image.YCbCrSubsampleRatio) *image.YCbCr {
	img := image.NewYCbCr(rect, sr)
	j := 0
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			iy := img.YOffset(x, y)
			ic := img.COffset(x, y)
			c := color.NRGBAModel.Convert(colors[j]).(color.NRGBA)
			img.Y[iy], img.Cb[ic], img.Cr[ic] = color.RGBToYCbCr(c.R, c.G, c.B)
			j++
		}
	}
	return img
}

func makeNRGBAImage(rect image.Rectangle, colors []color.Color) *image.NRGBA {
	img := image.NewNRGBA(rect)
	fillDrawImage(img, colors)
	return img
}

func fillDrawImage(img draw.Image, colors []color.Color) {
	colorsNRGBA := make([]color.NRGBA, len(colors))
	for i, c := range colors {
		nrgba := color.NRGBAModel.Convert(c).(color.NRGBA)
		nrgba.A = uint8(i % 256)
		colorsNRGBA[i] = nrgba
	}
	rect := img.Bounds()
	i := 0
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			img.Set(x, y, colorsNRGBA[i])
			i++
		}
	}
}

func readRow(img image.Image, y int) []uint8 {
	row := make([]byte, img.Bounds().Dx()*4)
	i := 0
	for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
		c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		row[i+0] = c.R
		row[i+1] = c.G
		row[i+2] = c.B
		row[i+3] = c.A
		i += 4
	}
	return row
}

func readColumn(img image.Image, x int) []uint8 {
	column := make([]byte, img.Bounds().Dy()*4)
	i := 0
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		column[i+0] = c.R
		column[i+1] = c.G
		column[i+2] = c.B
		column[i+3] = c.A
		i += 4
	}
	return column
}

func compareBytes(a, b []uint8, delta int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if absint(int(a[i])-int(b[i])) > delta {
			return false
		}
	}
	return true
}

// absint returns the absolute value of i.
func absint(i int) int {
	if i < 0 {
		return -i
	}
	return i
}
