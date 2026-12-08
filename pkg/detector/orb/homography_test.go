package orb

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helper to build a simple translation-like set of correspondences
func makeCorrespondences(n int, dx, dy float64) []Correspondence {
	pts := make([]Correspondence, n)
	for i := 0; i < n; i++ {
		x := float64(i * 10)
		y := float64(i * 7)
		pts[i] = Correspondence{
			Src: Point{X: x, Y: y},
			Dst: Point{X: x + dx, Y: y + dy},
		}
	}
	return pts
}

func TestComputeHomography_TooFewPoints(t *testing.T) {
	opts := HomographyOptions{
		Iterations:            100,
		ReprojectionThreshold: 5.0,
		MinInliers:            4,
	}

	// fewer than 4 points
	_, ok := ComputeHomography(opts, makeCorrespondences(3, 10, 5))
	assert.False(t, ok)

	_, ok = ComputeHomography(opts, nil)
	assert.False(t, ok)
}

func TestComputeHomography_InvalidOptions(t *testing.T) {
	corr := makeCorrespondences(10, 5, 3)

	// zero iterations
	_, ok := ComputeHomography(HomographyOptions{
		Iterations:            0,
		ReprojectionThreshold: 5.0,
		MinInliers:            4,
	}, corr)
	assert.False(t, ok)

	// zero threshold
	_, ok = ComputeHomography(HomographyOptions{
		Iterations:            50,
		ReprojectionThreshold: 0,
		MinInliers:            4,
	}, corr)
	assert.False(t, ok)

	// negative values
	_, ok = ComputeHomography(HomographyOptions{
		Iterations:            -1,
		ReprojectionThreshold: -1,
		MinInliers:            4,
	}, corr)
	assert.False(t, ok)
}

func TestComputeHomography_SuccessPureTranslation(t *testing.T) {
	// Well-distributed grid of points (avoids accidental collinearity)
	corr := make([]Correspondence, 0, 36)
	dx, dy := 20.0, -8.0
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			x := float64(i * 50)
			y := float64(j * 40)
			corr = append(corr, Correspondence{
				Src: Point{X: x, Y: y},
				Dst: Point{X: x + dx, Y: y + dy},
			})
		}
	}

	opts := HomographyOptions{
		Iterations:            2000,
		ReprojectionThreshold: 10.0,
		MinInliers:            8,
	}

	result, ok := ComputeHomography(opts, corr)
	assert.True(t, ok)
	assert.GreaterOrEqual(t, len(result.Inliers), opts.MinInliers)
	assert.Less(t, result.MeanError, 5.0)

	// Soft check: the translation components should be in the right ballpark
	// after normalizing by h[2][2]
	h := result.Homography
	if math.Abs(h[2][2]) > 1e-8 {
		tx := h[0][2] / h[2][2]
		ty := h[1][2] / h[2][2]
		assert.InDelta(t, dx, tx, 15.0)
		assert.InDelta(t, dy, ty, 15.0)
	}
}

func TestComputeHomography_WithOutliers(t *testing.T) {
	good := makeCorrespondences(20, 15.0, 8.0)
	outliers := []Correspondence{
		{Src: Point{0, 0}, Dst: Point{200, 300}},
		{Src: Point{20, 20}, Dst: Point{-100, 400}},
		{Src: Point{40, 40}, Dst: Point{500, -50}},
		{Src: Point{60, 10}, Dst: Point{0, 500}},
		{Src: Point{10, 80}, Dst: Point{-300, 100}},
	}
	corr := append(good, outliers...)

	opts := HomographyOptions{
		Iterations:            800,
		ReprojectionThreshold: 6.0,
		MinInliers:            12,
	}

	result, ok := ComputeHomography(opts, corr)
	require.True(t, ok)

	assert.GreaterOrEqual(t, len(result.Inliers), 12)
	assert.Less(t, result.MeanError, 3.0)
}

func TestComputeHomography_NotEnoughInliers(t *testing.T) {
	corr := makeCorrespondences(5, 10, 10)

	opts := HomographyOptions{
		Iterations:            100,
		ReprojectionThreshold: 3.0,
		MinInliers:            20,
	}

	_, ok := ComputeHomography(opts, corr)
	assert.False(t, ok)
}

func TestComputeHomography_DegeneratePoints(t *testing.T) {
	// All points collinear (both src and dst)
	corr := make([]Correspondence, 8)
	for i := 0; i < 8; i++ {
		x := float64(i * 10)
		corr[i] = Correspondence{
			Src: Point{X: x, Y: x},         // y = x
			Dst: Point{X: x + 5, Y: x + 5}, // still collinear
		}
	}

	opts := HomographyOptions{
		Iterations:            100,
		ReprojectionThreshold: 5.0,
		MinInliers:            6,
	}

	result, ok := ComputeHomography(opts, corr)

	assert.False(t, ok)
	assert.Empty(t, result.Inliers)
	assert.Equal(t, 0.0, result.MeanError)
}

func TestComputeHomography_ResultStructure(t *testing.T) {
	// Plenty of well-distributed points
	corr := make([]Correspondence, 0, 25)
	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			x := float64(i * 40)
			y := float64(j * 30)
			corr = append(corr, Correspondence{
				Src: Point{X: x, Y: y},
				Dst: Point{X: x + 10, Y: y - 5},
			})
		}
	}

	opts := HomographyOptions{
		Iterations:            1000,
		ReprojectionThreshold: 8.0,
		MinInliers:            6,
	}

	result, ok := ComputeHomography(opts, corr)
	assert.True(t, ok)

	// Structure checks (only reached on success)
	require.NotEmpty(t, result.Inliers)
	assert.GreaterOrEqual(t, len(result.Inliers), opts.MinInliers)
	assert.False(t, math.IsNaN(result.MeanError))
	assert.False(t, math.IsInf(result.MeanError, 0))
	assert.GreaterOrEqual(t, result.MeanError, 0.0)

	for _, idx := range result.Inliers {
		assert.GreaterOrEqual(t, idx, 0)
		assert.Less(t, idx, len(corr))
	}
}
