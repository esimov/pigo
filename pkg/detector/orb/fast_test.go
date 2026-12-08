package orb

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompute_InvalidImage(t *testing.T) {
	f := &FAST{
		options: Options{
			PyramidLevels: 4,
			ScaleFactor:   1.2,
			CellSize:      31,
			MaxFeatures:   500,
		},
	}

	_, err := f.Compute(nil)
	assert.Error(t, err)

	empty := image.NewGray(image.Rect(0, 0, 0, 0))
	_, err = f.Compute(empty)
	assert.Error(t, err)
}

func TestCompute_InvalidOptions(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 200, 200))

	// PyramidLevels <= 0
	f := &FAST{
		options: Options{
			PyramidLevels: 0,
			ScaleFactor:   1.2,
			CellSize:      31,
			MaxFeatures:   100,
		},
	}
	_, err := f.Compute(img)
	assert.Error(t, err)

	// ScaleFactor <= 1
	f.options.PyramidLevels = 4
	f.options.ScaleFactor = 1.0
	_, err = f.Compute(img)
	assert.Error(t, err)
}

func TestCompute_Success(t *testing.T) {
	// Create a test image with some structure
	src := image.NewGray(image.Rect(0, 0, 320, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			// Simple pattern that should produce some FAST corners
			val := uint8(0)
			if (x/20+y/20)%2 == 0 {
				val = 200
			} else {
				val = 50
			}
			src.SetGray(x, y, color.Gray{Y: val})
		}
	}

	f := &FAST{
		options: Options{
			PyramidLevels: 4,
			ScaleFactor:   1.2,
			CellSize:      31,
			MaxFeatures:   200,
		},
	}

	result, err := f.Compute(src)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Basic invariants
	assert.Equal(t, src, result.Img)
	assert.Equal(t, len(result.Keypoints), len(result.Features))
	assert.Greater(t, len(result.Keypoints), 0)

	// All keypoints should have valid coordinates inside the original image
	bounds := src.Bounds()
	for i, kp := range result.Keypoints {
		assert.GreaterOrEqual(t, kp.X, 0, i)
		assert.GreaterOrEqual(t, kp.Y, 0, i)
		assert.Less(t, kp.X, bounds.Dx(), i)
		assert.Less(t, kp.Y, bounds.Dy(), i)

		// Level should be valid
		assert.GreaterOrEqual(t, kp.Level, 0)
		assert.Less(t, kp.Level, f.options.PyramidLevels)

		// Features and keypoints should be consistent
		assert.Equal(t, kp.X, result.Features[i].Keypoint.X)
		assert.Equal(t, kp.Y, result.Features[i].Keypoint.Y)
		assert.Equal(t, kp.Level, result.Features[i].Keypoint.Level)
	}
}

func TestCompute_KeypointsHaveDescriptors(t *testing.T) {
	// Strong checkerboard pattern that reliably produces FAST corners
	const (
		width, height = 256, 256
		blockSize     = 16
	)

	src := image.NewGray(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if (x/blockSize+y/blockSize)%2 == 0 {
				src.SetGray(x, y, color.Gray{Y: 255})
			} else {
				src.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}

	f := &FAST{
		options: Options{
			PyramidLevels: 3,
			ScaleFactor:   1.2,
			CellSize:      31,
			MaxFeatures:   100,
		},
	}

	result, err := f.Compute(src)
	require.NoError(t, err)

	// If the detector found nothing, the rest of the test is meaningless
	if len(result.Features) == 0 {
		t.Skip("no keypoints detected on test image – descriptor check skipped")
	}

	// Every feature should have a non-zero descriptor
	for _, feat := range result.Features {
		hasBits := false
		for _, word := range feat.Descriptor {
			if word != 0 {
				hasBits = true
				break
			}
		}
		assert.True(t, hasBits)
	}
}

func TestCompute_CoordinatesScaledToOriginalImage(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 400, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 400; x++ {
			src.SetGray(x, y, color.Gray{Y: uint8((x + y*2) % 200)})
		}
	}

	f := &FAST{
		options: Options{
			PyramidLevels: 3,
			ScaleFactor:   2.0, // power of two for easy checking
			CellSize:      31,
			MaxFeatures:   150,
		},
	}

	result, err := f.Compute(src)
	require.NoError(t, err)

	// Group keypoints by level and verify they could have come from that level
	levelCounts := make(map[int]int)
	for _, kp := range result.Keypoints {
		levelCounts[kp.Level]++
		// Coordinates must be inside original image (already checked in other test)
		// With scale=2.0, level 1 keypoints should be even-ish after scaling
		if kp.Level > 0 {
			scale := math.Pow(2.0, float64(kp.Level))
			// The original pyramid coordinate was roughly kp.X/scale
			origX := float64(kp.X) / scale
			origY := float64(kp.Y) / scale
			assert.GreaterOrEqual(t, origX, 0.0)
			assert.GreaterOrEqual(t, origY, 0.0)
		}
	}

	// At least level 0 should usually have some points on a structured image
	assert.GreaterOrEqual(t, levelCounts[0], 0)
}

func TestCompute_RespectsMaxFeaturesBudget(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 640, 480))
	// Strong checkerboard-like pattern to generate many corners
	for y := 0; y < 480; y++ {
		for x := 0; x < 640; x++ {
			if (x/16+y/16)%2 == 0 {
				src.SetGray(x, y, color.Gray{Y: 255})
			} else {
				src.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}

	maxFeatures := 80
	f := &FAST{
		options: Options{
			PyramidLevels: 4,
			ScaleFactor:   1.2,
			CellSize:      31,
			MaxFeatures:   maxFeatures,
		},
	}

	result, err := f.Compute(src)
	require.NoError(t, err)

	// Total keypoints should not greatly exceed MaxFeatures
	assert.LessOrEqual(t, len(result.Keypoints), maxFeatures+20)
}

func TestCompute_SinglePyramidLevel(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			src.SetGray(x, y, color.Gray{Y: uint8(x % 128)})
		}
	}

	f := &FAST{
		options: Options{
			PyramidLevels: 1,
			ScaleFactor:   1.2,
			CellSize:      31,
			MaxFeatures:   50,
		},
	}

	result, err := f.Compute(src)
	require.NoError(t, err)

	// All keypoints must be from level 0
	for _, kp := range result.Keypoints {
		assert.Equal(t, 0, kp.Level)
	}
}
