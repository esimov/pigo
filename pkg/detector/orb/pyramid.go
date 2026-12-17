package orb

import (
	"errors"
	"image"
	"math"
)

// PyramidLevel holds the downsampled image and its scale metadata.
type PyramidLevel struct {
	Image *image.Gray
	Scale float64
}

type Pyramid struct {
	Levels []PyramidLevel
}

// BuildPyramid builds an anti-aliased image pyramid by using a bilinear resize approach.
// It collects and stack up the provided source image at different resolutions.
// For better estimation and efficiency the image is converted to grayscale mode.
func (f *FAST) BuildPyramid(src *image.Gray) (*Pyramid, error) {
	if src == nil || src.Bounds().Dx() <= 0 || src.Bounds().Dy() <= 0 {
		return nil, errors.New("ORB: invalid image")
	}
	if f.options.PyramidLevels <= 0 {
		return nil, errors.New("ORB: levels must be greater than zero")
	}
	if f.options.ScaleFactor <= 1 {
		return nil, errors.New("ORB: scale factor must be greater than one")
	}

	bounds := src.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()
	pyramidLevel := make([]PyramidLevel, 0, f.options.PyramidLevels)

	currentImg := gaussianBlurGray(src)
	pyramidLevel = append(pyramidLevel, PyramidLevel{
		Image: currentImg,
		Scale: 1.0,
	})

	// Construct the subsequent pyramid levels from level 1, since the first level corresponds to the original image.
	for level := 1; level < f.options.PyramidLevels; level++ {
		scale := math.Pow(f.options.ScaleFactor, float64(level))
		dstW := int(math.Round(float64(srcW) / scale))
		dstH := int(math.Round(float64(srcH) / scale))

		// Stop early if the image becomes too small for feature patches (e.g., 31x31)
		if dstW < f.options.CellSize || dstH < f.options.CellSize {
			break
		}

		// 1. Resize from the previous blurred level using bilinear interpolation
		resized := resizeBilinear(currentImg, dstW, dstH)

		// 2. Smooth the new level before feature detection & next downsample
		img := gaussianBlurGray(resized)

		pyramidLevel = append(pyramidLevel, PyramidLevel{
			Image: img,
			Scale: scale,
		})
	}

	return &Pyramid{Levels: pyramidLevel}, nil
}

// resizeBilinear resizes src to dstW x dstH using bilinear interpolation.
func resizeBilinear(src *image.Gray, dstW, dstH int) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, dstW, dstH))
	srcW := src.Bounds().Dx()
	srcH := src.Bounds().Dy()

	scaleX := float64(srcW) / float64(dstW)
	scaleY := float64(srcH) / float64(dstH)

	// Precompute X coordinates and weights once to speed up row loops
	x0s := make([]int, dstW)
	x1s := make([]int, dstW)
	wx0s := make([]float64, dstW)
	wx1s := make([]float64, dstW)

	for x := 0; x < dstW; x++ {
		srcX := (float64(x)+0.5)*scaleX - 0.5
		x0 := int(math.Floor(srcX))
		wx1s[x] = srcX - float64(x0)
		wx0s[x] = 1.0 - wx1s[x]
		x0s[x] = clampInt(x0, 0, srcW-1)
		x1s[x] = clampInt(x0+1, 0, srcW-1)
	}

	for y := 0; y < dstH; y++ {
		srcY := (float64(y)+0.5)*scaleY - 0.5
		y0 := int(math.Floor(srcY))
		wy1 := srcY - float64(y0)
		wy0 := 1.0 - wy1

		y0 = clampInt(y0, 0, srcH-1)
		y1 := clampInt(y0+1, 0, srcH-1)

		row0 := y0 * src.Stride
		row1 := y1 * src.Stride
		dstRow := y * dst.Stride

		for x := 0; x < dstW; x++ {
			p00 := float64(src.Pix[row0+x0s[x]])
			p10 := float64(src.Pix[row0+x1s[x]])
			p01 := float64(src.Pix[row1+x0s[x]])
			p11 := float64(src.Pix[row1+x1s[x]])

			top := p00*wx0s[x] + p10*wx1s[x]
			bot := p01*wx0s[x] + p11*wx1s[x]
			val := top*wy0 + bot*wy1

			dst.Pix[dstRow+x] = uint8(math.Round(val))
		}
	}

	return dst
}

// gaussianBlurGray applies a fast Gaussian filter to the source image.
// It does in two pass, first on horizontal and then on vertical
// direction to improve the CPU cache locality.
func gaussianBlurGray(src *image.Gray) *image.Gray {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	temp := make([]float32, width*height)
	dst := image.NewGray(image.Rect(0, 0, width, height))
	kernel := [5]float32{1, 4, 6, 4, 1}

	// Horizontal pass
	for y := 0; y < height; y++ {
		row := y * src.Stride
		for x := 0; x < width; x++ {
			var sum float32
			for k := -2; k <= 2; k++ {
				sx := clampInt(x+k, 0, width-1)
				sum += float32(src.Pix[row+sx]) * kernel[k+2]
			}
			temp[y*width+x] = sum / 16.0
		}
	}

	// Vertical pass
	for y := 0; y < height; y++ {
		dstRow := y * dst.Stride
		for x := 0; x < width; x++ {
			var sum float32
			for k := -2; k <= 2; k++ {
				sy := clampInt(y+k, 0, height-1)
				sum += temp[sy*width+x] * kernel[k+2]
			}
			dst.Pix[dstRow+x] = uint8(math.Round(float64(sum) / 16.0))
		}
	}

	return dst
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
