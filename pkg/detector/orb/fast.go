package orb

import (
	"errors"
	"image"
	"math"
)

type FAST struct {
	Img       *image.Gray
	Keypoints []Keypoint
	Features  []Feature
	options   Options
}

type Options struct {
	PyramidLevels int
	MaxFeatures   int
	ScaleFactor   float64
	CellSize      int
}

// NewFAST creates the FAST constructor with the normalized parameters.
func NewFAST(opts Options) *FAST {
	normalizeOptions(&opts)

	return &FAST{
		options: opts,
	}
}

func DefaultOptions() Options {
	return Options{
		PyramidLevels: 8,
		MaxFeatures:   500,
		ScaleFactor:   1.4,
		CellSize:      32,
	}
}

func normalizeOptions(opts *Options) {
	defaultOpts := DefaultOptions()

	if opts.PyramidLevels <= 1 {
		opts.PyramidLevels = defaultOpts.PyramidLevels
	}

	if opts.MaxFeatures <= 1 {
		opts.MaxFeatures = defaultOpts.MaxFeatures
	}

	if opts.ScaleFactor < 1.0 {
		opts.ScaleFactor = defaultOpts.ScaleFactor
	}

	if opts.CellSize <= 1 {
		opts.CellSize = defaultOpts.CellSize
	}
}

// Compute does the following things:
//  1. based on the source image it computes the pyramid levels using a bilinear resize method.
//  2. performs the FAST key detection and description on each pyramid level using a 16-pixel
//     Bresenham ring around the center pixel candidate.
//  3. distributes the key points across the pyramid levels.
//  4. after computing the keypoints orientation, runs a 256-bit rotated BRIEF descriptor over
//     a keypoint at (cx, cy) to detect the level features.
func (f *FAST) Compute(src *image.Gray) (*FAST, error) {
	f.Img = src

	pyramid, err := f.BuildPyramid(src)
	if err != nil {
		return nil, err
	}

	budgets := f.computeFeatureBudgets()

	features := make([]Feature, 0)
	finalKeypoints := make([]Keypoint, 0)

	for level, pyramidLevel := range pyramid.Levels {
		levelFAST := &FAST{
			Img:     pyramidLevel.Image,
			options: f.options,
		}

		// Perform the key detection and description on pyramid level.
		keypoints := levelFAST.keypoints(0, 20)
		keypoints = levelFAST.distributeKeypoints(keypoints, budgets[level], f.options.CellSize)
		keypoints = levelFAST.filterDescriptorBorder(keypoints, bitPattern31[:])

		for i := range keypoints {
			levelFAST.computeOrientation(&keypoints[i], patchRadius)
		}

		levelFeatures, err := levelFAST.computeDescriptors(keypoints, bitPattern31[:])
		if err != nil {
			return nil, err
		}

		for i := range levelFeatures {
			kp := &levelFeatures[i].Keypoint

			kp.Level = level

			// Convert the keypoint position back to original image coordinates.
			kp.X = int(math.Round(float64(kp.X) * pyramidLevel.Scale))
			kp.Y = int(math.Round(float64(kp.Y) * pyramidLevel.Scale))

			finalKeypoints = append(finalKeypoints, *kp)
			features = append(features, levelFeatures[i])
		}
	}

	return &FAST{
		Img:       src,
		Keypoints: finalKeypoints,
		Features:  features,
	}, nil
}

// computeFutureBudgets distributes the maxFeatures across pyramid levels proportional to level area.
// In a highly textured image the feature points can be condensed into a smaller area only of the whole image.
// The homography estimation will be more accurate if we distribute the feature points over the entire object.
func (f *FAST) computeFeatureBudgets() []int {
	budgets := make([]int, f.options.PyramidLevels)
	if f.options.MaxFeatures <= 0 || f.options.PyramidLevels <= 0 || f.options.ScaleFactor <= 1.0 {
		return budgets
	}
	if f.options.PyramidLevels == 1 {
		budgets[0] = f.options.MaxFeatures
		return budgets
	}

	factor := 1.0 / (f.options.ScaleFactor * f.options.ScaleFactor)
	n := float64(f.options.MaxFeatures) * (1.0 - factor) /
		(1.0 - math.Pow(factor, float64(f.options.PyramidLevels)))

	sumFeatures := 0
	for level := 0; level < f.options.PyramidLevels-1; level++ {
		count := int(math.Round(n))
		budgets[level] = count
		sumFeatures += count
		n *= factor
	}

	budgets[f.options.PyramidLevels-1] = max(f.options.MaxFeatures-sumFeatures, 0)

	return budgets
}

func (f *FAST) computeDescriptors(keypoints []Keypoint, pattern []BriefPair) ([]Feature, error) {
	features := make([]Feature, 0, len(keypoints))

	for _, kp := range keypoints {
		descriptor, err := f.computeDescriptor(kp, pattern)
		if err != nil {
			return nil, err
		}

		features = append(features, Feature{
			Keypoint:   kp,
			Descriptor: descriptor,
		})
	}

	return features, nil
}

// computeDescriptor computes the 256-bit rotated BRIEF descriptor for a keypoint at (cx, cy).
// Assumes gray is already Gaussian-smoothed and (cx, cy) has at least a 16px border.
func (f *FAST) computeDescriptor(kp Keypoint, pattern []BriefPair) (Descriptor, error) {
	var descriptor Descriptor

	if len(pattern) != descriptorLength {
		return descriptor, errors.New("ORB: BRIEF pattern must contain exactly 256 pairs")
	}

	cosT := math.Cos(kp.Angle)
	sinT := math.Sin(kp.Angle)

	for i, p := range pattern {
		x1, y1 := float64(p.A.X), float64(p.A.Y)
		x2, y2 := float64(p.B.X), float64(p.B.Y)

		// Rotate both endpoints by keypoint orientation angle
		rx1 := int(math.Round(x1*cosT - y1*sinT))
		ry1 := int(math.Round(x1*sinT + y1*cosT))

		rx2 := int(math.Round(x2*cosT - y2*sinT))
		ry2 := int(math.Round(x2*sinT + y2*cosT))

		// Sample intensities from the smoothed image
		i1 := f.Img.Pix[(kp.Y+ry1)*f.Img.Stride+(kp.X+rx1)]
		i2 := f.Img.Pix[(kp.Y+ry2)*f.Img.Stride+(kp.X+rx2)]

		if i1 < i2 {
			// Activate the bit i in the 4*64 bytes length descriptor,
			// while leaving the other 63 bits untouched.
			descriptor[i>>6] |= 1 << (uint(i) & 63)
		}
	}

	return descriptor, nil
}

// computeOrientation computes the keypoint orientation using the intensity centroid of a circular patch.
func (f *FAST) computeOrientation(kp *Keypoint, r int) {
	var m10, m01 int64

	for y := -r; y <= r; y++ {
		maxX := int(math.Sqrt(float64(r*r - y*y)))

		for x := -maxX; x <= maxX; x++ {
			px := kp.X + x
			py := kp.Y + y

			intensity := int64(f.Img.Pix[py*f.Img.Stride+px])

			m10 += int64(x) * intensity
			m01 += int64(y) * intensity
		}
	}

	kp.Angle = math.Atan2(float64(m01), float64(m10))
}

func borderDescriptor(pattern []BriefPair) int {
	border := 0.0

	for _, pair := range pattern {
		distanceA := math.Hypot(float64(pair.A.X), float64(pair.A.Y))
		distanceB := math.Hypot(float64(pair.B.X), float64(pair.B.Y))

		border = math.Max(border, math.Max(distanceA, distanceB))
	}

	return int(math.Ceil(border))
}
