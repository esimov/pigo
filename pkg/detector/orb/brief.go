package orb

import (
	"math"
	"math/bits"
)

const (
	descriptorLength = 256
	patchRadius      = 15
)

type Feature struct {
	Keypoint   Keypoint
	Descriptor Descriptor
}

type BriefPoint struct {
	X, Y int
}

type BriefPair struct {
	A, B BriefPoint
}

// bitPattern31 contains the exact 256 learned coordinate pairs from OpenCV's
// bit_pattern_31_[256*4] table for a 31x31 patch size.
var bitPattern31 = [256]BriefPair{
	{BriefPoint{8, -3}, BriefPoint{9, 5}}, {BriefPoint{4, 2}, BriefPoint{7, -12}}, {BriefPoint{-11, 9}, BriefPoint{-8, 2}}, {BriefPoint{7, -12}, BriefPoint{12, -13}},
	{BriefPoint{2, -13}, BriefPoint{2, 12}}, {BriefPoint{1, -7}, BriefPoint{1, 6}}, {BriefPoint{-2, -10}, BriefPoint{-2, -4}}, {BriefPoint{-13, -13}, BriefPoint{-11, -8}},
	{BriefPoint{-13, -3}, BriefPoint{-12, -9}}, {BriefPoint{10, 4}, BriefPoint{11, 9}}, {BriefPoint{-13, -8}, BriefPoint{-8, -9}}, {BriefPoint{-11, 7}, BriefPoint{-9, 12}},
	{BriefPoint{7, 7}, BriefPoint{12, 6}}, {BriefPoint{-4, -5}, BriefPoint{-3, 0}}, {BriefPoint{-13, 2}, BriefPoint{-12, -3}}, {BriefPoint{-9, 0}, BriefPoint{-7, 5}},
	{BriefPoint{12, -6}, BriefPoint{12, -1}}, {BriefPoint{-3, 6}, BriefPoint{-2, 12}}, {BriefPoint{-6, -13}, BriefPoint{-4, -8}}, {BriefPoint{11, -13}, BriefPoint{12, -8}},
	{BriefPoint{4, 7}, BriefPoint{5, 1}}, {BriefPoint{5, -3}, BriefPoint{10, -3}}, {BriefPoint{3, -7}, BriefPoint{6, 12}}, {BriefPoint{-8, -7}, BriefPoint{-6, -2}},
	{BriefPoint{-2, 11}, BriefPoint{-1, -10}}, {BriefPoint{-13, 12}, BriefPoint{-8, 10}}, {BriefPoint{-7, 3}, BriefPoint{-5, -3}}, {BriefPoint{-4, 2}, BriefPoint{-3, 7}},
	{BriefPoint{-10, -12}, BriefPoint{-6, 11}}, {BriefPoint{5, -12}, BriefPoint{6, -7}}, {BriefPoint{5, -6}, BriefPoint{7, -1}}, {BriefPoint{1, 0}, BriefPoint{4, -5}},
	{BriefPoint{9, 11}, BriefPoint{11, -13}}, {BriefPoint{4, 7}, BriefPoint{4, 12}}, {BriefPoint{2, -1}, BriefPoint{4, 4}}, {BriefPoint{-4, -12}, BriefPoint{-2, 7}},
	{BriefPoint{-8, -5}, BriefPoint{-7, -10}}, {BriefPoint{4, 11}, BriefPoint{9, 12}}, {BriefPoint{0, -8}, BriefPoint{1, -13}}, {BriefPoint{-13, -2}, BriefPoint{-8, 2}},
	{BriefPoint{-3, -2}, BriefPoint{-2, 3}}, {BriefPoint{-6, 9}, BriefPoint{-4, -9}}, {BriefPoint{8, 12}, BriefPoint{10, 7}}, {BriefPoint{0, 9}, BriefPoint{1, 3}},
	{BriefPoint{7, -5}, BriefPoint{11, -10}}, {BriefPoint{-13, -6}, BriefPoint{-11, 0}}, {BriefPoint{10, 7}, BriefPoint{12, 1}}, {BriefPoint{-6, -3}, BriefPoint{-6, 12}},
	{BriefPoint{10, -9}, BriefPoint{12, -4}}, {BriefPoint{-13, 8}, BriefPoint{-8, -12}}, {BriefPoint{-13, 0}, BriefPoint{-8, -4}}, {BriefPoint{3, 3}, BriefPoint{7, 8}},
	{BriefPoint{5, 7}, BriefPoint{10, -7}}, {BriefPoint{-1, 7}, BriefPoint{1, -12}}, {BriefPoint{3, -10}, BriefPoint{5, 6}}, {BriefPoint{2, -4}, BriefPoint{3, -10}},
	{BriefPoint{-13, 0}, BriefPoint{-13, 5}}, {BriefPoint{-13, -7}, BriefPoint{-12, 12}}, {BriefPoint{-13, 3}, BriefPoint{-11, 8}}, {BriefPoint{-7, 12}, BriefPoint{-4, 7}},
	{BriefPoint{6, -10}, BriefPoint{12, 8}}, {BriefPoint{-9, -1}, BriefPoint{-7, -6}}, {BriefPoint{-2, -5}, BriefPoint{0, 12}}, {BriefPoint{-12, 5}, BriefPoint{-7, 5}},
	{BriefPoint{3, -10}, BriefPoint{8, -13}}, {BriefPoint{-7, -7}, BriefPoint{-4, 5}}, {BriefPoint{-3, -2}, BriefPoint{-1, -7}}, {BriefPoint{2, 9}, BriefPoint{5, -11}},
	{BriefPoint{-11, -13}, BriefPoint{-5, -13}}, {BriefPoint{-1, 6}, BriefPoint{0, -1}}, {BriefPoint{5, -3}, BriefPoint{5, 2}}, {BriefPoint{-4, -13}, BriefPoint{-4, 12}},
	{BriefPoint{-9, -6}, BriefPoint{-9, 6}}, {BriefPoint{-12, -10}, BriefPoint{-8, -4}}, {BriefPoint{10, 2}, BriefPoint{12, -3}}, {BriefPoint{7, 12}, BriefPoint{12, 12}},
	{BriefPoint{-7, -13}, BriefPoint{-6, 5}}, {BriefPoint{-4, 9}, BriefPoint{-3, 4}}, {BriefPoint{7, -1}, BriefPoint{12, 2}}, {BriefPoint{-7, 6}, BriefPoint{-5, 1}},
	{BriefPoint{-13, 11}, BriefPoint{-12, 5}}, {BriefPoint{-3, 7}, BriefPoint{-2, -6}}, {BriefPoint{7, -8}, BriefPoint{12, -7}}, {BriefPoint{-13, -7}, BriefPoint{-11, -12}},
	{BriefPoint{1, -3}, BriefPoint{12, 12}}, {BriefPoint{2, -6}, BriefPoint{3, 0}}, {BriefPoint{-4, 3}, BriefPoint{-2, -13}}, {BriefPoint{-1, -13}, BriefPoint{1, 9}},
	{BriefPoint{7, 1}, BriefPoint{8, -6}}, {BriefPoint{1, -1}, BriefPoint{3, 12}}, {BriefPoint{9, 1}, BriefPoint{12, 6}}, {BriefPoint{-1, -9}, BriefPoint{-1, 3}},
	{BriefPoint{-13, -13}, BriefPoint{-10, 5}}, {BriefPoint{7, 7}, BriefPoint{10, 12}}, {BriefPoint{12, -5}, BriefPoint{12, 9}}, {BriefPoint{6, 3}, BriefPoint{7, 11}},
	{BriefPoint{5, -13}, BriefPoint{6, 10}}, {BriefPoint{2, -12}, BriefPoint{2, 3}}, {BriefPoint{3, 8}, BriefPoint{4, -6}}, {BriefPoint{2, 6}, BriefPoint{12, -13}},
	{BriefPoint{9, -12}, BriefPoint{10, 3}}, {BriefPoint{-8, 4}, BriefPoint{-7, 9}}, {BriefPoint{-11, 12}, BriefPoint{-4, -6}}, {BriefPoint{1, 12}, BriefPoint{2, -8}},
	{BriefPoint{6, -9}, BriefPoint{7, -4}}, {BriefPoint{2, 3}, BriefPoint{3, -2}}, {BriefPoint{6, 3}, BriefPoint{11, 0}}, {BriefPoint{3, -3}, BriefPoint{8, -8}},
	{BriefPoint{7, 8}, BriefPoint{9, 3}}, {BriefPoint{-11, -5}, BriefPoint{-6, -4}}, {BriefPoint{-10, 11}, BriefPoint{-5, 10}}, {BriefPoint{-5, -8}, BriefPoint{-3, 12}},
	{BriefPoint{-10, 5}, BriefPoint{-9, 0}}, {BriefPoint{8, -1}, BriefPoint{12, -6}}, {BriefPoint{4, -6}, BriefPoint{6, -11}}, {BriefPoint{-10, 12}, BriefPoint{-8, 7}},
	{BriefPoint{4, -2}, BriefPoint{6, 7}}, {BriefPoint{-2, 0}, BriefPoint{-2, 12}}, {BriefPoint{-5, -8}, BriefPoint{-5, 2}}, {BriefPoint{7, -6}, BriefPoint{10, 12}},
	{BriefPoint{-9, -13}, BriefPoint{-8, -8}}, {BriefPoint{-5, -13}, BriefPoint{-5, -2}}, {BriefPoint{8, -8}, BriefPoint{9, -13}}, {BriefPoint{-9, -11}, BriefPoint{-9, 0}},
	{BriefPoint{1, -8}, BriefPoint{1, -2}}, {BriefPoint{7, -4}, BriefPoint{9, 1}}, {BriefPoint{-2, 1}, BriefPoint{-1, -4}}, {BriefPoint{11, -6}, BriefPoint{12, -11}},
	{BriefPoint{-12, -9}, BriefPoint{-6, 4}}, {BriefPoint{3, 7}, BriefPoint{7, 12}}, {BriefPoint{5, 5}, BriefPoint{10, 8}}, {BriefPoint{0, -4}, BriefPoint{2, 8}},
	{BriefPoint{-9, 12}, BriefPoint{-5, -13}}, {BriefPoint{0, 7}, BriefPoint{2, 12}}, {BriefPoint{-1, 2}, BriefPoint{1, 7}}, {BriefPoint{5, 11}, BriefPoint{7, -9}},
	{BriefPoint{3, 5}, BriefPoint{6, -8}}, {BriefPoint{-13, -4}, BriefPoint{-8, 9}}, {BriefPoint{-5, 9}, BriefPoint{-3, -3}}, {BriefPoint{-4, -7}, BriefPoint{-3, -12}},
	{BriefPoint{6, 5}, BriefPoint{8, 0}}, {BriefPoint{-7, 6}, BriefPoint{-6, 12}}, {BriefPoint{-13, 6}, BriefPoint{-5, -2}}, {BriefPoint{1, -10}, BriefPoint{3, 10}},
	{BriefPoint{4, 1}, BriefPoint{8, -4}}, {BriefPoint{-2, -2}, BriefPoint{2, -13}}, {BriefPoint{2, -12}, BriefPoint{12, 12}}, {BriefPoint{-2, -13}, BriefPoint{0, -6}},
	{BriefPoint{4, 1}, BriefPoint{9, 3}}, {BriefPoint{-6, -10}, BriefPoint{-3, -5}}, {BriefPoint{-3, -13}, BriefPoint{-1, 1}}, {BriefPoint{7, 5}, BriefPoint{12, -11}},
	{BriefPoint{4, -2}, BriefPoint{5, -7}}, {BriefPoint{-13, 9}, BriefPoint{-9, -5}}, {BriefPoint{7, 1}, BriefPoint{8, 6}}, {BriefPoint{7, -8}, BriefPoint{7, 6}},
	{BriefPoint{-7, -4}, BriefPoint{-7, 1}}, {BriefPoint{-8, 11}, BriefPoint{-7, -8}}, {BriefPoint{-13, 6}, BriefPoint{-12, -8}}, {BriefPoint{2, 4}, BriefPoint{3, 9}},
	{BriefPoint{10, -5}, BriefPoint{12, 3}}, {BriefPoint{-6, -5}, BriefPoint{-6, 7}}, {BriefPoint{8, -3}, BriefPoint{9, -8}}, {BriefPoint{2, -12}, BriefPoint{2, 8}},
	{BriefPoint{-11, -2}, BriefPoint{-10, 3}}, {BriefPoint{-12, -13}, BriefPoint{-7, -9}}, {BriefPoint{-11, 0}, BriefPoint{-10, -5}}, {BriefPoint{5, -3}, BriefPoint{11, 8}},
	{BriefPoint{-2, -13}, BriefPoint{-1, 12}}, {BriefPoint{-1, -8}, BriefPoint{0, 9}}, {BriefPoint{-13, -11}, BriefPoint{-12, -5}}, {BriefPoint{-10, -2}, BriefPoint{-10, 11}},
	{BriefPoint{-3, 9}, BriefPoint{-2, -13}}, {BriefPoint{2, -3}, BriefPoint{3, 2}}, {BriefPoint{-9, -13}, BriefPoint{-4, 0}}, {BriefPoint{-4, 6}, BriefPoint{-3, -10}},
	{BriefPoint{-4, 12}, BriefPoint{-2, -7}}, {BriefPoint{-6, -11}, BriefPoint{-4, 9}}, {BriefPoint{6, -3}, BriefPoint{6, 11}}, {BriefPoint{-13, 11}, BriefPoint{-5, 5}},
	{BriefPoint{11, 11}, BriefPoint{12, 6}}, {BriefPoint{7, -5}, BriefPoint{12, -2}}, {BriefPoint{-1, 12}, BriefPoint{0, 7}}, {BriefPoint{-4, -8}, BriefPoint{-3, -2}},
	{BriefPoint{-7, 1}, BriefPoint{-6, 7}}, {BriefPoint{-13, -12}, BriefPoint{-8, -13}}, {BriefPoint{-7, -2}, BriefPoint{-6, -8}}, {BriefPoint{-8, 5}, BriefPoint{-6, -9}},
	{BriefPoint{-5, -1}, BriefPoint{-4, 5}}, {BriefPoint{-13, 7}, BriefPoint{-8, 10}}, {BriefPoint{1, 5}, BriefPoint{5, -13}}, {BriefPoint{1, 0}, BriefPoint{10, -13}},
	{BriefPoint{9, 12}, BriefPoint{10, -1}}, {BriefPoint{5, -8}, BriefPoint{10, -9}}, {BriefPoint{-1, 11}, BriefPoint{1, -13}}, {BriefPoint{-9, -3}, BriefPoint{-6, 2}},
	{BriefPoint{-1, -10}, BriefPoint{1, 12}}, {BriefPoint{-13, 1}, BriefPoint{-8, -10}}, {BriefPoint{8, -11}, BriefPoint{10, -6}}, {BriefPoint{2, -13}, BriefPoint{3, -6}},
	{BriefPoint{7, -13}, BriefPoint{12, -9}}, {BriefPoint{-10, -10}, BriefPoint{-5, -7}}, {BriefPoint{-10, -8}, BriefPoint{-8, -13}}, {BriefPoint{4, -6}, BriefPoint{8, 5}},
	{BriefPoint{3, 12}, BriefPoint{8, -13}}, {BriefPoint{-4, 2}, BriefPoint{-3, -3}}, {BriefPoint{5, -13}, BriefPoint{10, -12}}, {BriefPoint{4, -13}, BriefPoint{5, -1}},
	{BriefPoint{-9, 9}, BriefPoint{-4, 3}}, {BriefPoint{0, 3}, BriefPoint{3, -9}}, {BriefPoint{-12, 1}, BriefPoint{-6, 1}}, {BriefPoint{3, 2}, BriefPoint{4, -8}},
	{BriefPoint{-10, -10}, BriefPoint{-10, 9}}, {BriefPoint{8, -13}, BriefPoint{12, 12}}, {BriefPoint{-8, -12}, BriefPoint{-6, -5}}, {BriefPoint{2, 2}, BriefPoint{3, 7}},
	{BriefPoint{10, 6}, BriefPoint{11, -8}}, {BriefPoint{6, 8}, BriefPoint{8, -12}}, {BriefPoint{-7, 10}, BriefPoint{-6, 5}}, {BriefPoint{-3, -9}, BriefPoint{-3, 9}},
	{BriefPoint{-1, -13}, BriefPoint{-1, 5}}, {BriefPoint{-3, -7}, BriefPoint{-3, 4}}, {BriefPoint{-8, -2}, BriefPoint{-8, 3}}, {BriefPoint{4, 2}, BriefPoint{12, 12}},
	{BriefPoint{2, -5}, BriefPoint{3, 11}}, {BriefPoint{6, -9}, BriefPoint{11, -13}}, {BriefPoint{3, -1}, BriefPoint{7, 12}}, {BriefPoint{11, -1}, BriefPoint{12, 4}},
	{BriefPoint{-3, 0}, BriefPoint{-3, 6}}, {BriefPoint{4, -11}, BriefPoint{4, 12}}, {BriefPoint{2, -4}, BriefPoint{2, 1}}, {BriefPoint{-10, -6}, BriefPoint{-8, 1}},
}

// Descriptor is an array of uint64s, with the total capacity equal to descriptorLength / 64 = 4.
// We opted to use uint64 instead of uint8, because it requires 8x fewer instructions to
// compute the Hamming distance, which is essentially counting the number
// of 1 bits of the source and destination image descriptor.
type Descriptor [descriptorLength / 64]uint64

// hammingDistance computes the bit difference between two 256-bit descriptors.
func (desc *Descriptor) hammingDistance(other Descriptor) int {
	var distance int

	for i := 0; i < len(desc); i++ {
		distance += bits.OnesCount64(desc[i] ^ other[i])
	}

	return distance
}

// generateBriefPattern generates a deterministic Gaussian-distributed 256-pair pattern
// clipped to the [-15, 15] patch radius.
func (f *FAST) generateBriefPattern() []BriefPair {
	return bitPattern31[:]
}

// Match represents a correspondence between a keypoint in Image A and Image B.
type Match struct {
	QueryIdx int // source image index
	TrainIdx int // destination image index
	Distance int
}

// Descriptors returns the feature descriptors.
func (f *FAST) Descriptors() []Descriptor {
	descriptors := make([]Descriptor, len(f.Features))

	for i := range f.Features {
		descriptors[i] = f.Features[i].Descriptor
	}

	return descriptors
}

// MatchDescriptors finds reliable matches between two sets of ORB descriptors.
func MatchDescriptors(query, train []Descriptor, maxDist int) []Match {
	if len(query) == 0 || len(train) < 2 {
		return nil
	}

	matches := make([]Match, 0, len(query))

	for idx, q := range query {
		bestDist := math.MaxInt
		bestTrainIdx := -1

		// Compare the query descriptor against every descriptor from the train descriptors.
		for j, t := range train {
			dist := q.hammingDistance(t)

			if dist < bestDist {
				bestDist = dist
				bestTrainIdx = j
			}
		}

		// Filter 1: Reject matches with too many differing bits (typically maxDist = 50..64)
		if bestTrainIdx == -1 || bestDist > maxDist {
			continue
		}

		matches = append(matches, Match{
			QueryIdx: idx,
			TrainIdx: bestTrainIdx,
			Distance: bestDist,
		})
	}

	return matches
}

// CrossCheckMatches cross checks a feature pair and filter out those which are not identical.
func CrossCheckMatches(forward, reverse []Match) []Match {
	reverseMap := make(map[int]int, len(reverse))

	for _, match := range reverse {
		reverseMap[match.QueryIdx] = match.TrainIdx
	}

	filtered := make([]Match, 0, len(forward))

	for _, match := range forward {
		queryIdx, ok := reverseMap[match.TrainIdx]
		if !ok {
			continue
		}

		if queryIdx == match.QueryIdx {
			filtered = append(filtered, match)
		}
	}

	return filtered
}

// BuildCorrespondences build the feature correspondences projected into the
// reference/scene image. From now on RANSAC does no longer needs
// to know anything about pyramid levels, ORB descriptors, or Match.
// RANSAC must operate in a single coordinate system, so both reference
// and scene keypoints must be converted to original-image coordinates.
func BuildCorrespondences(query, train []Feature, matches []Match, scaleFactor float64) []Correspondence {
	points := make([]Correspondence, 0, len(matches))

	for _, match := range matches {
		query := query[match.QueryIdx].Keypoint
		train := train[match.TrainIdx].Keypoint

		qScale := math.Pow(scaleFactor, float64(query.Level))
		tScale := math.Pow(scaleFactor, float64(train.Level))

		points = append(points, Correspondence{
			Src: Point{
				X: float64(query.X) * qScale,
				Y: float64(query.Y) * qScale,
			},
			Dst: Point{
				X: float64(train.X) * tScale,
				Y: float64(train.Y) * tScale,
			},
		})
	}

	return points
}
