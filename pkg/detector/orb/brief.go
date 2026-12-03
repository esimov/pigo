package orb

import (
	"math"
	"math/bits"
	"math/rand"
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
	pattern := make([]BriefPair, descriptorLength)

	rng := rand.New(rand.NewSource(42))
	sigma := float64(patchRadius) / 2.5

	clampOffset := func(v float64) int {
		iv := int(math.Round(v))
		if iv < -patchRadius {
			return -patchRadius
		}
		if iv > patchRadius {
			return patchRadius
		}
		return iv
	}

	for d := range descriptorLength {
		pointA := BriefPoint{
			X: clampOffset(rng.NormFloat64() * sigma),
			Y: clampOffset(rng.NormFloat64() * sigma),
		}
		pointB := BriefPoint{
			X: clampOffset(rng.NormFloat64() * sigma),
			Y: clampOffset(rng.NormFloat64() * sigma),
		}

		pattern[d] = BriefPair{
			A: pointA,
			B: pointB,
		}
	}

	return pattern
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
