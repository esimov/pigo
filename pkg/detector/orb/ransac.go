package orb

import (
	"math"
	"math/rand"
)

const (
	// hSize represents the dimension of randomly selected sample points.
	hSize            = 4
	numericalEpsilon = 1e-10
)

// RANSACOptions controls homography estimation.
type RANSACOptions struct {
	// Iterations is the maximum number of random samples.
	Iterations int

	// ReprojectionThreshold is the maximum pixel error for an inlier.
	ReprojectionThreshold float64

	// MinInliers is the minimum number of geometrically consistent
	// correspondences required for a successful result.
	MinInliers int
}

// RANSACResult contains the refined homography and its supporting matches.
type RANSACResult struct {
	Homography Homography
	Inliers    []int
	MeanError  float64
}

// Point represents a two-dimensional point in image coordinates.
type Point struct {
	X, Y float64
}

// Correspondence connects a point in the query/reference image to its
// matched point in the train/scene image.
type Correspondence struct {
	Src Point
	Dst Point
}

func NewRANSAC(opts RANSACOptions, correspondences []Correspondence) (RANSACResult, bool) {
	n := len(correspondences)
	if n < hSize {
		return RANSACResult{}, false
	}

	if opts.Iterations <= 0 || opts.ReprojectionThreshold <= 0 {
		return RANSACResult{}, false
	}

	minInliers := max(opts.MinInliers, hSize)

	bestInliers := make([]int, 0, len(correspondences))
	bestTotalError := math.Inf(1)

	rng := rand.New(rand.NewSource(42))

	for range opts.Iterations {
		// 1. Sample 4 distinct random match indices.
		idx := sampleFourDistinct(n, rng)
		sample := [hSize]Correspondence{
			correspondences[idx[0]],
			correspondences[idx[1]],
			correspondences[idx[2]],
			correspondences[idx[3]],
		}
		// 2. Reject degenerate sample points.
		if isDegenerateSample(sample) {
			continue
		}

		// 3. Fit candidate Homography from the 4 pairs
		homography, ok := computeHomography(sample[:])
		if !ok {
			continue
		}

		inliers, totalError := findInliers(
			correspondences,
			homography,
			opts.ReprojectionThreshold)

		if len(inliers) > len(bestInliers) ||
			(len(inliers) == len(bestInliers) &&
				totalError < bestTotalError) {

			bestInliers = inliers
			bestTotalError = totalError
		}
	}

	if len(bestInliers) < minInliers {
		return RANSACResult{}, false
	}

	// Re-estimate the transformation from every inlier rather than keeping
	// the model computed from only four random correspondences.
	inlierCorrespondences := make([]Correspondence, len(bestInliers))

	for i, index := range bestInliers {
		inlierCorrespondences[i] = correspondences[index]
	}

	refinedHomography, ok := computeHomography(inlierCorrespondences)
	if !ok {
		return RANSACResult{}, false
	}

	// Re-evaluate the refined model because refinement can slightly change
	// which correspondences fall inside the reprojection threshold.
	refinedInliers, totalError := findInliers(correspondences, refinedHomography, opts.ReprojectionThreshold)

	if len(refinedInliers) < minInliers {
		return RANSACResult{}, false
	}

	sameIndices := func(a, b []int) bool {
		if len(a) != len(b) {
			return false
		}

		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}

		return true
	}

	// Perform one final fit if the refined inlier set changed.
	if !sameIndices(bestInliers, refinedInliers) {
		inlierCorrespondences = make([]Correspondence, hSize)

		for i, index := range refinedInliers {
			inlierCorrespondences[i] = correspondences[index]
		}

		finalHomography, ok := computeHomography(inlierCorrespondences)
		if ok {
			refinedHomography = finalHomography
			refinedInliers, totalError = findInliers(correspondences, refinedHomography, opts.ReprojectionThreshold)
		}
	}

	return RANSACResult{
		Homography: refinedHomography,
		Inliers:    refinedInliers,
		MeanError:  math.Sqrt(totalError / float64(len(refinedInliers))),
	}, true
}

// Homography represents a 3x3 projective transformation matrix.
type Homography [3][3]float64

// transform applies the homography transformation to a point.
// It maps a point (x, y) from Image A into Image B using H matrix.
func (h Homography) transform(p Point) (Point, bool) {
	w := h[2][0]*p.X + h[2][1]*p.Y + h[2][2]

	if math.Abs(w) < numericalEpsilon {
		return Point{X: math.Inf(1), Y: math.Inf(1)}, false
	}

	// Transform the homogeneous coordinates given by H back
	// to the normal 2D coordinate system of the source image.
	projected := Point{
		X: (h[0][0]*p.X + h[0][1]*p.Y + h[0][2]) / w,
		Y: (h[1][0]*p.X + h[1][1]*p.Y + h[1][2]) / w,
	}

	return projected, h.isFinite()
}

func (h Homography) isFinite() bool {
	for row := range h {
		for _, value := range h[row] {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return false
			}
		}
	}

	return true
}

// sampleFourDistinct selects four distinct correspondence indices
// without running a full random permutation.
func sampleFourDistinct(n int, rng *rand.Rand) [hSize]int {
	var selected [hSize]int

	for i := range hSize {
		for {
			candidate := rng.Intn(n)
			duplicate := false
			for j := 0; j < i; j++ {
				if selected[j] == candidate {
					duplicate = true
					break
				}
			}
			if !duplicate {
				selected[i] = candidate
				break
			}
		}
	}

	return selected
}

// isDegenerateSample checks both source and destination point sets.
// A valid homography sample must not contain duplicate or nearly collinear points.
func isDegenerateSample(sample [hSize]Correspondence) bool {
	var src [hSize]Point
	var dst [hSize]Point

	for i, correspondence := range sample {
		src[i] = correspondence.Src
		dst[i] = correspondence.Dst
	}

	return pointsDegenerate(src) || pointsDegenerate(dst)
}

// Not every group of four matches can produce a stable homography.
// If the sample points are colinear there isn't enough two-dimensional
// geometric information to determine a projective transformation reliably.
// If the sample points doesn't form a valid triangle these are rejected.
func pointsDegenerate(points [hSize]Point) bool {
	const minimumArea = 1e-3

	triangles := [4][3]int{
		{0, 1, 2}, {0, 1, 3},
		{0, 2, 3}, {1, 2, 3},
	}

	for _, triangle := range triangles {
		a, b, c := points[triangle[0]], points[triangle[1]], points[triangle[2]]

		// Calculate the triangle area, which is essentially the cross product of its originating points.
		area := math.Abs((b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X))

		// We are interested only if the cross product of the three points forming the triangle
		// are close to zero, in which case these are nearly collinear, so we can omit them.
		if area < minimumArea {
			return true
		}
	}

	return false
}

func computeHomography(points []Correspondence) (Homography, bool) {
	n := len(points)

	if n < hSize {
		return Homography{}, false
	}

	var ata [8][8]float64
	var atb [8]float64

	src := make([]Point, n)
	dst := make([]Point, n)

	for i, c := range points {
		src[i] = c.Src
		dst[i] = c.Dst
	}

	// Normalize the original coordinate points using the Hartley normalization.
	// The average distance is sqrt(2), so they're roughly of comparable magnitude.
	normSrc, tSrc := normalizePoints(src)
	normDst, tDst := normalizePoints(dst)

	// Each correspondence point produces two rows, and since we have 4
	// correspondence points this results in a total of 8 equations,
	// meaning the final linear system will be a 8x8 matrix.
	for i := range points {
		x, y := normSrc[i].X, normSrc[i].Y
		u, v := normDst[i].X, normDst[i].Y

		rows := [2][8]float64{
			{x, y, 1, 0, 0, 0, -u * x, -u * y},
			{0, 0, 0, x, y, 1, -v * x, -v * y},
		}

		values := [2]float64{u, v}

		for r := range 2 {
			for j := range 8 {
				atb[j] += rows[r][j] * values[r]

				for k := range 8 {
					ata[j][k] += rows[r][j] * rows[r][k]
				}
			}
		}
	}

	hVec, ok := solveLinearSystem(ata, atb)
	if !ok {
		return Homography{}, false
	}

	hNorm := Homography{
		{hVec[0], hVec[1], hVec[2]},
		{hVec[3], hVec[4], hVec[5]},
		{hVec[6], hVec[7], 1},
	}

	h := matMul3x3(inverseHomography(tDst), matMul3x3(hNorm, tSrc))

	return normalizeHomography(h)
}

// normalizePoints reduces the huge variations of correspondence points
// using Hartley normalization formula. The normalized coordinates are
// usually small values around -2 to 2.
func normalizePoints(pts []Point) ([]Point, Homography) {
	// Compute the centroid.
	var centerX, centerY float64
	for _, p := range pts {
		centerX += p.X
		centerY += p.Y
	}
	n := float64(len(pts))
	centerX /= n
	centerY /= n

	// Calculate the mean distance.
	var meanDist float64
	for _, p := range pts {
		meanDist += math.Hypot(p.X-centerX, p.Y-centerY)
	}

	// Compute the scale.
	meanDist /= n
	scale := math.Sqrt2 / math.Max(meanDist, numericalEpsilon)

	norm := make([]Point, len(pts))
	for i, p := range pts {
		norm[i] = Point{
			X: (p.X - centerX) * scale,
			Y: (p.Y - centerY) * scale,
		}
	}
	// Construct the normalization matrix.
	t := Homography{
		{scale, 0, -centerX * scale},
		{0, scale, -centerY * scale},
		{0, 0, 1},
	}
	return norm, t
}

// solveLinearSystem solves the 8 × 8 linear system via Gauss-Jordan elimination.
// The scope of this function is to solve the 8 unknown H values needed for the
// homography estimation. 8 and not 9 unknown values, because conveniently we
// opted to use 1 as scale value for the last element in the 3 x 3 matrix.
func solveLinearSystem(ata [8][8]float64, atb [8]float64) ([8]float64, bool) {
	n := len(atb)
	for col := range n {
		pivot := col

		// Find the best pivot, which is the number with highest value.
		for row := col + 1; row < n; row++ {
			if math.Abs(ata[row][col]) > math.Abs(ata[pivot][col]) {
				pivot = row
			}
		}

		// Check whether the system is solvable.
		if math.Abs(ata[pivot][col]) < numericalEpsilon {
			return [8]float64{}, false
		}

		// swap the equation.
		ata[col], ata[pivot] = ata[pivot], ata[col]
		atb[col], atb[pivot] = atb[pivot], atb[col]

		div := ata[col][col]

		// Divide the equation so the coefficient of the current unknown becomes 1.
		for j := col; j < n; j++ {
			ata[col][j] /= div
		}
		atb[col] /= div

		// Eliminate the column so the pivot becomes the only non-zero value in its column.
		for row := 0; row < n; row++ {
			if row == col { // keep the pivot
				continue
			}

			factor := ata[row][col]

			for j := col; j < n; j++ {
				ata[row][j] -= factor * ata[col][j]
			}

			atb[row] -= factor * atb[col]
		}
	}

	return atb, true
}

// inverseHomography transforms the linear system homography results back to the original coordinates.
// This operation is required, because we opted to normalize the original coordinate points,
// using the Hartley normalization method. If we haven't done this, the system would certainly
// contain values with very different magnitudes.
func inverseHomography(h Homography) Homography {
	det :=
		h[0][0]*(h[1][1]*h[2][2]-h[1][2]*h[2][1]) -
			h[0][1]*(h[1][0]*h[2][2]-h[1][2]*h[2][0]) +
			h[0][2]*(h[1][0]*h[2][1]-h[1][1]*h[2][0])

	if math.Abs(det) < numericalEpsilon {
		return Homography{}
	}

	invDet := 1.0 / det

	inv := Homography{
		{
			(h[1][1]*h[2][2] - h[1][2]*h[2][1]) * invDet,
			(h[0][2]*h[2][1] - h[0][1]*h[2][2]) * invDet,
			(h[0][1]*h[1][2] - h[0][2]*h[1][1]) * invDet,
		},
		{
			(h[1][2]*h[2][0] - h[1][0]*h[2][2]) * invDet,
			(h[0][0]*h[2][2] - h[0][2]*h[2][0]) * invDet,
			(h[0][2]*h[1][0] - h[0][0]*h[1][2]) * invDet,
		},
		{
			(h[1][0]*h[2][1] - h[1][1]*h[2][0]) * invDet,
			(h[0][1]*h[2][0] - h[0][0]*h[2][1]) * invDet,
			(h[0][0]*h[1][1] - h[0][1]*h[1][0]) * invDet,
		},
	}

	return inv
}

func matMul3x3(ata, atb Homography) Homography {
	var h Homography

	for row := range 3 {
		for col := range 3 {
			for k := range 3 {
				h[row][col] += ata[row][k] * atb[k][col]
			}
		}
	}

	return h
}

func normalizeHomography(h Homography) (Homography, bool) {
	scale := h[2][2]

	if math.Abs(scale) < numericalEpsilon {
		return Homography{}, false
	}

	for row := range 3 {
		for col := range 3 {
			h[row][col] /= scale
		}
	}

	return h, h.isFinite()
}

// findInliers returns correspondence indices whose squared reprojection error
// is within the configured threshold.
func findInliers(correspondences []Correspondence, homography Homography, threshold float64) ([]int, float64) {
	inliers := make([]int, 0, len(correspondences))
	totalError := 0.0

	for i, correspondence := range correspondences {
		projected, ok := homography.transform(correspondence.Src)
		if !ok {
			continue
		}

		dx := projected.X - correspondence.Dst.X
		dy := projected.Y - correspondence.Dst.Y
		errorSquared := dx*dx + dy*dy

		if errorSquared <= threshold {
			inliers = append(inliers, i)
			totalError += errorSquared
		}
	}

	return inliers, totalError
}
