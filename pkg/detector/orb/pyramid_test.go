package orb

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildPyramid_InvalidImage(t *testing.T) {
	f := &FAST{options: Options{PyramidLevels: 8, ScaleFactor: 1.2, CellSize: 31}}

	_, err := f.BuildPyramid(nil)
	assert.EqualError(t, err, "ORB: invalid image")

	empty := image.NewGray(image.Rect(0, 0, 0, 0))
	_, err = f.BuildPyramid(empty)
	assert.EqualError(t, err, "ORB: invalid image")

	zeroW := image.NewGray(image.Rect(0, 0, 0, 100))
	_, err = f.BuildPyramid(zeroW)
	assert.EqualError(t, err, "ORB: invalid image")
}

func TestBuildPyramid_InvalidOptions(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 200, 200))

	f := &FAST{options: Options{PyramidLevels: 0, ScaleFactor: 1.2, CellSize: 31}}
	_, err := f.BuildPyramid(img)
	assert.EqualError(t, err, "ORB: levels must be greater than zero")

	f.options.PyramidLevels = -1
	_, err = f.BuildPyramid(img)
	assert.EqualError(t, err, "ORB: levels must be greater than zero")

	f = &FAST{options: Options{PyramidLevels: 4, ScaleFactor: 1.0, CellSize: 31}}
	_, err = f.BuildPyramid(img)
	assert.EqualError(t, err, "ORB: scale factor must be greater than one")

	f.options.ScaleFactor = 0.8
	_, err = f.BuildPyramid(img)
	assert.EqualError(t, err, "ORB: scale factor must be greater than one")
}

func TestBuildPyramid_Success(t *testing.T) {
	// Create a simple test image
	src := image.NewGray(image.Rect(0, 0, 320, 240))
	for x := 0; x < 320; x++ {
		for y := 0; y < 240; y++ {
			src.SetGray(x, y, color.Gray{Y: uint8((x + y) % 256)})
		}
	}

	f := &FAST{
		options: Options{
			PyramidLevels: 5,
			ScaleFactor:   1.2,
			CellSize:      31,
		},
	}

	pyramid, err := f.BuildPyramid(src)
	require.NoError(t, err)
	require.NotNil(t, pyramid)
	require.GreaterOrEqual(t, len(pyramid.Levels), 1)

	// Level 0 must be the blurred original (scale = 1.0)
	assert.Equal(t, 1.0, pyramid.Levels[0].Scale)
	assert.Equal(t, 320, pyramid.Levels[0].Image.Bounds().Dx())
	assert.Equal(t, 240, pyramid.Levels[0].Image.Bounds().Dy())

	// Subsequent levels must have decreasing size and increasing scale
	prevW, prevH := 320, 240
	for i := 1; i < len(pyramid.Levels); i++ {
		level := pyramid.Levels[i]
		expectedScale := math.Pow(1.2, float64(i))
		assert.InDelta(t, expectedScale, level.Scale, 1e-6)

		assert.Less(t, level.Image.Bounds().Dx(), prevW)
		assert.Less(t, level.Image.Bounds().Dy(), prevH)
		assert.GreaterOrEqual(t, level.Image.Bounds().Dx(), f.options.CellSize)
		assert.GreaterOrEqual(t, level.Image.Bounds().Dy(), f.options.CellSize)

		prevW = level.Image.Bounds().Dx()
		prevH = level.Image.Bounds().Dy()
	}
}

func TestBuildPyramid_EarlyStopWhenTooSmall(t *testing.T) {
	// Small image that will stop early
	src := image.NewGray(image.Rect(0, 0, 100, 80))

	f := &FAST{
		options: Options{
			PyramidLevels: 10, // request many levels
			ScaleFactor:   1.5,
			CellSize:      31,
		},
	}

	pyramid, err := f.BuildPyramid(src)
	require.NoError(t, err)
	require.NotNil(t, pyramid)

	// Should have stopped before reaching 10 levels
	assert.Less(t, len(pyramid.Levels), 10)
	assert.GreaterOrEqual(t, len(pyramid.Levels), 1)

	// Last level must still be large enough
	last := pyramid.Levels[len(pyramid.Levels)-1]
	assert.GreaterOrEqual(t, last.Image.Bounds().Dx(), f.options.CellSize)
	assert.GreaterOrEqual(t, last.Image.Bounds().Dy(), f.options.CellSize)
}

func TestBuildPyramid_SingleLevel(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 200, 200))

	f := &FAST{
		options: Options{
			PyramidLevels: 1,
			ScaleFactor:   1.2,
			CellSize:      31,
		},
	}

	pyramid, err := f.BuildPyramid(src)
	require.NoError(t, err)
	require.Len(t, pyramid.Levels, 1)
	assert.Equal(t, 1.0, pyramid.Levels[0].Scale)
	assert.Equal(t, 200, pyramid.Levels[0].Image.Bounds().Dx())
	assert.Equal(t, 200, pyramid.Levels[0].Image.Bounds().Dy())
}

func TestBuildPyramid_ScaleFactors(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 640, 480))

	f := &FAST{
		options: Options{
			PyramidLevels: 4,
			ScaleFactor:   2.0,
			CellSize:      31,
		},
	}

	pyramid, err := f.BuildPyramid(src)
	require.NoError(t, err)

	expectedScales := []float64{1.0, 2.0, 4.0, 8.0}
	require.Len(t, pyramid.Levels, len(expectedScales))

	for i, exp := range expectedScales {
		assert.InDelta(t, exp, pyramid.Levels[i].Scale, 1e-9)
		expectedW := int(math.Round(640 / exp))
		expectedH := int(math.Round(480 / exp))
		assert.Equal(t, expectedW, pyramid.Levels[i].Image.Bounds().Dx())
		assert.Equal(t, expectedH, pyramid.Levels[i].Image.Bounds().Dy())
	}
}
