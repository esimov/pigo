package orb

import (
	"math"
	"math/bits"
)

const (
	nBins            = 30
	binSize          = 2 * math.Pi / nBins // 12 degrees
	descriptorLength = 256
	patchRadius      = 15
)

// Feature struct englobe the Keypoint struct together with the feature descriptor.
type Feature struct {
	Keypoint   Keypoint
	Descriptor Descriptor
}

type briefPoint struct {
	X, Y int
}

// BriefPair is just a basic struct used to compare two BRIEF point.
type BriefPair struct {
	A, B briefPoint
}

// bitPattern31 contains the exact 256 learned coordinate pairs from OpenCV's
// bit_pattern_31_[256*4] table for a 31x31 patch size.
var bitPattern31 = [256]BriefPair{
	{briefPoint{8, -3}, briefPoint{9, 5}}, {briefPoint{4, 2}, briefPoint{7, -12}}, {briefPoint{-11, 9}, briefPoint{-8, 2}}, {briefPoint{7, -12}, briefPoint{12, -13}},
	{briefPoint{2, -13}, briefPoint{2, 12}}, {briefPoint{1, -7}, briefPoint{1, 6}}, {briefPoint{-2, -10}, briefPoint{-2, -4}}, {briefPoint{-13, -13}, briefPoint{-11, -8}},
	{briefPoint{-13, -3}, briefPoint{-12, -9}}, {briefPoint{10, 4}, briefPoint{11, 9}}, {briefPoint{-13, -8}, briefPoint{-8, -9}}, {briefPoint{-11, 7}, briefPoint{-9, 12}},
	{briefPoint{7, 7}, briefPoint{12, 6}}, {briefPoint{-4, -5}, briefPoint{-3, 0}}, {briefPoint{-13, 2}, briefPoint{-12, -3}}, {briefPoint{-9, 0}, briefPoint{-7, 5}},
	{briefPoint{12, -6}, briefPoint{12, -1}}, {briefPoint{-3, 6}, briefPoint{-2, 12}}, {briefPoint{-6, -13}, briefPoint{-4, -8}}, {briefPoint{11, -13}, briefPoint{12, -8}},
	{briefPoint{4, 7}, briefPoint{5, 1}}, {briefPoint{5, -3}, briefPoint{10, -3}}, {briefPoint{3, -7}, briefPoint{6, 12}}, {briefPoint{-8, -7}, briefPoint{-6, -2}},
	{briefPoint{-2, 11}, briefPoint{-1, -10}}, {briefPoint{-13, 12}, briefPoint{-8, 10}}, {briefPoint{-7, 3}, briefPoint{-5, -3}}, {briefPoint{-4, 2}, briefPoint{-3, 7}},
	{briefPoint{-10, -12}, briefPoint{-6, 11}}, {briefPoint{5, -12}, briefPoint{6, -7}}, {briefPoint{5, -6}, briefPoint{7, -1}}, {briefPoint{1, 0}, briefPoint{4, -5}},
	{briefPoint{9, 11}, briefPoint{11, -13}}, {briefPoint{4, 7}, briefPoint{4, 12}}, {briefPoint{2, -1}, briefPoint{4, 4}}, {briefPoint{-4, -12}, briefPoint{-2, 7}},
	{briefPoint{-8, -5}, briefPoint{-7, -10}}, {briefPoint{4, 11}, briefPoint{9, 12}}, {briefPoint{0, -8}, briefPoint{1, -13}}, {briefPoint{-13, -2}, briefPoint{-8, 2}},
	{briefPoint{-3, -2}, briefPoint{-2, 3}}, {briefPoint{-6, 9}, briefPoint{-4, -9}}, {briefPoint{8, 12}, briefPoint{10, 7}}, {briefPoint{0, 9}, briefPoint{1, 3}},
	{briefPoint{7, -5}, briefPoint{11, -10}}, {briefPoint{-13, -6}, briefPoint{-11, 0}}, {briefPoint{10, 7}, briefPoint{12, 1}}, {briefPoint{-6, -3}, briefPoint{-6, 12}},
	{briefPoint{10, -9}, briefPoint{12, -4}}, {briefPoint{-13, 8}, briefPoint{-8, -12}}, {briefPoint{-13, 0}, briefPoint{-8, -4}}, {briefPoint{3, 3}, briefPoint{7, 8}},
	{briefPoint{5, 7}, briefPoint{10, -7}}, {briefPoint{-1, 7}, briefPoint{1, -12}}, {briefPoint{3, -10}, briefPoint{5, 6}}, {briefPoint{2, -4}, briefPoint{3, -10}},
	{briefPoint{-13, 0}, briefPoint{-13, 5}}, {briefPoint{-13, -7}, briefPoint{-12, 12}}, {briefPoint{-13, 3}, briefPoint{-11, 8}}, {briefPoint{-7, 12}, briefPoint{-4, 7}},
	{briefPoint{6, -10}, briefPoint{12, 8}}, {briefPoint{-9, -1}, briefPoint{-7, -6}}, {briefPoint{-2, -5}, briefPoint{0, 12}}, {briefPoint{-12, 5}, briefPoint{-7, 5}},
	{briefPoint{3, -10}, briefPoint{8, -13}}, {briefPoint{-7, -7}, briefPoint{-4, 5}}, {briefPoint{-3, -2}, briefPoint{-1, -7}}, {briefPoint{2, 9}, briefPoint{5, -11}},
	{briefPoint{-11, -13}, briefPoint{-5, -13}}, {briefPoint{-1, 6}, briefPoint{0, -1}}, {briefPoint{5, -3}, briefPoint{5, 2}}, {briefPoint{-4, -13}, briefPoint{-4, 12}},
	{briefPoint{-9, -6}, briefPoint{-9, 6}}, {briefPoint{-12, -10}, briefPoint{-8, -4}}, {briefPoint{10, 2}, briefPoint{12, -3}}, {briefPoint{7, 12}, briefPoint{12, 12}},
	{briefPoint{-7, -13}, briefPoint{-6, 5}}, {briefPoint{-4, 9}, briefPoint{-3, 4}}, {briefPoint{7, -1}, briefPoint{12, 2}}, {briefPoint{-7, 6}, briefPoint{-5, 1}},
	{briefPoint{-13, 11}, briefPoint{-12, 5}}, {briefPoint{-3, 7}, briefPoint{-2, -6}}, {briefPoint{7, -8}, briefPoint{12, -7}}, {briefPoint{-13, -7}, briefPoint{-11, -12}},
	{briefPoint{1, -3}, briefPoint{12, 12}}, {briefPoint{2, -6}, briefPoint{3, 0}}, {briefPoint{-4, 3}, briefPoint{-2, -13}}, {briefPoint{-1, -13}, briefPoint{1, 9}},
	{briefPoint{7, 1}, briefPoint{8, -6}}, {briefPoint{1, -1}, briefPoint{3, 12}}, {briefPoint{9, 1}, briefPoint{12, 6}}, {briefPoint{-1, -9}, briefPoint{-1, 3}},
	{briefPoint{-13, -13}, briefPoint{-10, 5}}, {briefPoint{7, 7}, briefPoint{10, 12}}, {briefPoint{12, -5}, briefPoint{12, 9}}, {briefPoint{6, 3}, briefPoint{7, 11}},
	{briefPoint{5, -13}, briefPoint{6, 10}}, {briefPoint{2, -12}, briefPoint{2, 3}}, {briefPoint{3, 8}, briefPoint{4, -6}}, {briefPoint{2, 6}, briefPoint{12, -13}},
	{briefPoint{9, -12}, briefPoint{10, 3}}, {briefPoint{-8, 4}, briefPoint{-7, 9}}, {briefPoint{-11, 12}, briefPoint{-4, -6}}, {briefPoint{1, 12}, briefPoint{2, -8}},
	{briefPoint{6, -9}, briefPoint{7, -4}}, {briefPoint{2, 3}, briefPoint{3, -2}}, {briefPoint{6, 3}, briefPoint{11, 0}}, {briefPoint{3, -3}, briefPoint{8, -8}},
	{briefPoint{7, 8}, briefPoint{9, 3}}, {briefPoint{-11, -5}, briefPoint{-6, -4}}, {briefPoint{-10, 11}, briefPoint{-5, 10}}, {briefPoint{-5, -8}, briefPoint{-3, 12}},
	{briefPoint{-10, 5}, briefPoint{-9, 0}}, {briefPoint{8, -1}, briefPoint{12, -6}}, {briefPoint{4, -6}, briefPoint{6, -11}}, {briefPoint{-10, 12}, briefPoint{-8, 7}},
	{briefPoint{4, -2}, briefPoint{6, 7}}, {briefPoint{-2, 0}, briefPoint{-2, 12}}, {briefPoint{-5, -8}, briefPoint{-5, 2}}, {briefPoint{7, -6}, briefPoint{10, 12}},
	{briefPoint{-9, -13}, briefPoint{-8, -8}}, {briefPoint{-5, -13}, briefPoint{-5, -2}}, {briefPoint{8, -8}, briefPoint{9, -13}}, {briefPoint{-9, -11}, briefPoint{-9, 0}},
	{briefPoint{1, -8}, briefPoint{1, -2}}, {briefPoint{7, -4}, briefPoint{9, 1}}, {briefPoint{-2, 1}, briefPoint{-1, -4}}, {briefPoint{11, -6}, briefPoint{12, -11}},
	{briefPoint{-12, -9}, briefPoint{-6, 4}}, {briefPoint{3, 7}, briefPoint{7, 12}}, {briefPoint{5, 5}, briefPoint{10, 8}}, {briefPoint{0, -4}, briefPoint{2, 8}},
	{briefPoint{-9, 12}, briefPoint{-5, -13}}, {briefPoint{0, 7}, briefPoint{2, 12}}, {briefPoint{-1, 2}, briefPoint{1, 7}}, {briefPoint{5, 11}, briefPoint{7, -9}},
	{briefPoint{3, 5}, briefPoint{6, -8}}, {briefPoint{-13, -4}, briefPoint{-8, 9}}, {briefPoint{-5, 9}, briefPoint{-3, -3}}, {briefPoint{-4, -7}, briefPoint{-3, -12}},
	{briefPoint{6, 5}, briefPoint{8, 0}}, {briefPoint{-7, 6}, briefPoint{-6, 12}}, {briefPoint{-13, 6}, briefPoint{-5, -2}}, {briefPoint{1, -10}, briefPoint{3, 10}},
	{briefPoint{4, 1}, briefPoint{8, -4}}, {briefPoint{-2, -2}, briefPoint{2, -13}}, {briefPoint{2, -12}, briefPoint{12, 12}}, {briefPoint{-2, -13}, briefPoint{0, -6}},
	{briefPoint{4, 1}, briefPoint{9, 3}}, {briefPoint{-6, -10}, briefPoint{-3, -5}}, {briefPoint{-3, -13}, briefPoint{-1, 1}}, {briefPoint{7, 5}, briefPoint{12, -11}},
	{briefPoint{4, -2}, briefPoint{5, -7}}, {briefPoint{-13, 9}, briefPoint{-9, -5}}, {briefPoint{7, 1}, briefPoint{8, 6}}, {briefPoint{7, -8}, briefPoint{7, 6}},
	{briefPoint{-7, -4}, briefPoint{-7, 1}}, {briefPoint{-8, 11}, briefPoint{-7, -8}}, {briefPoint{-13, 6}, briefPoint{-12, -8}}, {briefPoint{2, 4}, briefPoint{3, 9}},
	{briefPoint{10, -5}, briefPoint{12, 3}}, {briefPoint{-6, -5}, briefPoint{-6, 7}}, {briefPoint{8, -3}, briefPoint{9, -8}}, {briefPoint{2, -12}, briefPoint{2, 8}},
	{briefPoint{-11, -2}, briefPoint{-10, 3}}, {briefPoint{-12, -13}, briefPoint{-7, -9}}, {briefPoint{-11, 0}, briefPoint{-10, -5}}, {briefPoint{5, -3}, briefPoint{11, 8}},
	{briefPoint{-2, -13}, briefPoint{-1, 12}}, {briefPoint{-1, -8}, briefPoint{0, 9}}, {briefPoint{-13, -11}, briefPoint{-12, -5}}, {briefPoint{-10, -2}, briefPoint{-10, 11}},
	{briefPoint{-3, 9}, briefPoint{-2, -13}}, {briefPoint{2, -3}, briefPoint{3, 2}}, {briefPoint{-9, -13}, briefPoint{-4, 0}}, {briefPoint{-4, 6}, briefPoint{-3, -10}},
	{briefPoint{-4, 12}, briefPoint{-2, -7}}, {briefPoint{-6, -11}, briefPoint{-4, 9}}, {briefPoint{6, -3}, briefPoint{6, 11}}, {briefPoint{-13, 11}, briefPoint{-5, 5}},
	{briefPoint{11, 11}, briefPoint{12, 6}}, {briefPoint{7, -5}, briefPoint{12, -2}}, {briefPoint{-1, 12}, briefPoint{0, 7}}, {briefPoint{-4, -8}, briefPoint{-3, -2}},
	{briefPoint{-7, 1}, briefPoint{-6, 7}}, {briefPoint{-13, -12}, briefPoint{-8, -13}}, {briefPoint{-7, -2}, briefPoint{-6, -8}}, {briefPoint{-8, 5}, briefPoint{-6, -9}},
	{briefPoint{-5, -1}, briefPoint{-4, 5}}, {briefPoint{-13, 7}, briefPoint{-8, 10}}, {briefPoint{1, 5}, briefPoint{5, -13}}, {briefPoint{1, 0}, briefPoint{10, -13}},
	{briefPoint{9, 12}, briefPoint{10, -1}}, {briefPoint{5, -8}, briefPoint{10, -9}}, {briefPoint{-1, 11}, briefPoint{1, -13}}, {briefPoint{-9, -3}, briefPoint{-6, 2}},
	{briefPoint{-1, -10}, briefPoint{1, 12}}, {briefPoint{-13, 1}, briefPoint{-8, -10}}, {briefPoint{8, -11}, briefPoint{10, -6}}, {briefPoint{2, -13}, briefPoint{3, -6}},
	{briefPoint{7, -13}, briefPoint{12, -9}}, {briefPoint{-10, -10}, briefPoint{-5, -7}}, {briefPoint{-10, -8}, briefPoint{-8, -13}}, {briefPoint{4, -6}, briefPoint{8, 5}},
	{briefPoint{3, 12}, briefPoint{8, -13}}, {briefPoint{-4, 2}, briefPoint{-3, -3}}, {briefPoint{5, -13}, briefPoint{10, -12}}, {briefPoint{4, -13}, briefPoint{5, -1}},
	{briefPoint{-9, 9}, briefPoint{-4, 3}}, {briefPoint{0, 3}, briefPoint{3, -9}}, {briefPoint{-12, 1}, briefPoint{-6, 1}}, {briefPoint{3, 2}, briefPoint{4, -8}},
	{briefPoint{-10, -10}, briefPoint{-10, 9}}, {briefPoint{8, -13}, briefPoint{12, 12}}, {briefPoint{-8, -12}, briefPoint{-6, -5}}, {briefPoint{2, 2}, briefPoint{3, 7}},
	{briefPoint{10, 6}, briefPoint{11, -8}}, {briefPoint{6, 8}, briefPoint{8, -12}}, {briefPoint{-7, 10}, briefPoint{-6, 5}}, {briefPoint{-3, -9}, briefPoint{-3, 9}},
	{briefPoint{-1, -13}, briefPoint{-1, 5}}, {briefPoint{-3, -7}, briefPoint{-3, 4}}, {briefPoint{-8, -2}, briefPoint{-8, 3}}, {briefPoint{4, 2}, briefPoint{12, 12}},
	{briefPoint{2, -5}, briefPoint{3, 11}}, {briefPoint{6, -9}, briefPoint{11, -13}}, {briefPoint{3, -1}, briefPoint{7, 12}}, {briefPoint{11, -1}, briefPoint{12, 4}},
	{briefPoint{-3, 0}, briefPoint{-3, 6}}, {briefPoint{4, -11}, briefPoint{4, 12}}, {briefPoint{2, -4}, briefPoint{2, 1}}, {briefPoint{-10, -6}, briefPoint{-8, 1}},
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
		secondBestDist := math.MaxInt
		bestTrainIdx := -1

		// Compare the query descriptor against every descriptor from the train descriptors.
		for j, t := range train {
			dist := q.hammingDistance(t)

			if dist < bestDist {
				secondBestDist = bestDist
				bestDist = dist
				bestTrainIdx = j
			} else if dist < secondBestDist {
				secondBestDist = dist
			}
		}

		// Reject weak matches
		if bestTrainIdx == -1 || bestDist > maxDist {
			continue
		}

		// Lowe's ratio test (0.75–0.8 is typical for ORB)
		if secondBestDist != math.MaxInt && float64(bestDist)/float64(secondBestDist) > 0.85 {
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

// CrossCheckMatch cross checks a feature pair and filter out those which are not identical.
func CrossCheckMatch(forward, reverse []Match) []Match {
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
func BuildCorrespondences(query, train []Feature, matches []Match) []Correspondence {
	points := make([]Correspondence, 0, len(matches))

	for _, match := range matches {
		query := query[match.QueryIdx].Keypoint
		train := train[match.TrainIdx].Keypoint

		points = append(points, Correspondence{
			Src: Point{
				X: float64(query.X),
				Y: float64(query.Y),
			},
			Dst: Point{
				X: float64(train.X),
				Y: float64(train.Y),
			},
		})
	}

	return points
}
