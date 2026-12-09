package orb

import (
	"math"
	"sort"
)

// Keypoint holds all the relevant information about a detected
// feature point, meant to be analyzed later by the BRIEF descriptor.
type Keypoint struct {
	X     int
	Y     int
	Level int
	Score int
	Angle float64
}

// 16-pixel Bresenham circle offsets (radius 3) around center (0, 0)
var circleOffsets = [16][2]int{
	{0, -3}, {1, -3}, {2, -2}, {3, -1},
	{3, 0}, {3, 1}, {2, 2}, {1, 3},
	{0, 3}, {-1, 3}, {-2, 2}, {-3, 1},
	{-3, 0}, {-3, -1}, {-2, -2}, {-1, -3},
}

// keypoints detects FAST-9 corners across all scales
// using a 16-pixel Bresenham ring around a center candidate pixel.
func (f *FAST) keypoints(level, threshold int) []Keypoint {
	bounds := f.Img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	keypoints := make([]Keypoint, 0)

	// Minimum 3-pixel border required for the radius-3 Bresenham circle
	const border = 3

	// FAST circle has radius 3, so ignore the 3-pixel border.
	for y := 3; y < height-3; y++ {
		for x := 3; x < width-border; x++ {
			if !f.isCorner(x, y, threshold) {
				continue
			}

			keypoints = append(keypoints, Keypoint{
				X:     x,
				Y:     y,
				Level: level,
				Score: f.computeScore(x, y),
			})
		}
	}

	return f.nonMaxSuppression(keypoints)
}

// distributeKeypoints divides the total target keypoint budget N
// across all pyramid levels proportionally to each level's pixel area.
func (f *FAST) distributeKeypoints(keypoints []Keypoint, limit int, cellSize int) []Keypoint {
	if limit <= 0 {
		return nil
	}
	if len(keypoints) <= limit {
		return keypoints
	}

	bounds := f.Img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil
	}

	// Optional: auto-compute cellSize if <= 0 so grid cells roughly match the target limit
	if cellSize <= 0 {
		cellSize = max(1, int(math.Sqrt(float64(width*height)/float64(limit))))
	}

	cols := (width + cellSize - 1) / cellSize
	rows := (height + cellSize - 1) / cellSize
	cells := make([][]Keypoint, rows*cols)

	for _, kp := range keypoints {
		col := (kp.X - bounds.Min.X) / cellSize
		row := (kp.Y - bounds.Min.Y) / cellSize
		if col < 0 || col >= cols || row < 0 || row >= rows {
			continue
		}
		i := row*cols + col
		cells[i] = append(cells[i], kp)
	}

	selected := make([]Keypoint, 0, rows*cols)
	remaining := make([]Keypoint, 0, len(keypoints))

	for _, cell := range cells {
		if len(cell) == 0 {
			continue
		}

		// Find strongest keypoint in O(n) without sorting the whole cell
		bestIdx := 0
		for i := 1; i < len(cell); i++ {
			if cell[i].Score > cell[bestIdx].Score {
				bestIdx = i
			}
		}

		selected = append(selected, cell[bestIdx])

		// Add the rest to remaining
		for i, kp := range cell {
			if i != bestIdx {
				remaining = append(remaining, kp)
			}
		}
	}

	sort.Slice(selected, func(i, j int) bool {
		return selected[i].Score > selected[j].Score
	})

	if len(selected) >= limit {
		return selected[:limit]
	}

	sort.Slice(remaining, func(i, j int) bool {
		return remaining[i].Score > remaining[j].Score
	})

	needed := min(limit-len(selected), len(remaining))

	return append(selected, remaining[:needed]...)
}

// filterDescriptorBorder filters the keypoints based on their radius.
// Since FAST needs only 3x3 pixel border, but ORB orientation operates
// with a radius of 15, this introduces an important constraint:
// the keypoints with smaller border radius are filtered out.
func (f *FAST) filterDescriptorBorder(keypoints []Keypoint, pattern []BriefPair) []Keypoint {
	bounds := f.Img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil
	}

	filtered := make([]Keypoint, 0)

	border := borderDescriptor(pattern)

	for _, kp := range keypoints {
		if kp.X < border || kp.X >= width-border ||
			kp.Y < border || kp.Y >= height-border {
			continue
		}

		filtered = append(filtered, kp)
	}

	return filtered
}

// isCorner detects if the pixels around the center of the sampled candidate pixel forms a circle.
func (f *FAST) isCorner(x, y, threshold int) bool {
	center := int(f.Img.Pix[y*f.Img.Stride+x])

	bright := center + threshold
	dark := center - threshold

	// Repeat the process for each of the preselected 16 points of the circle.
	for start := range 16 {
		brighter := true
		darker := true

		// Choosing 9 as the minimum pixel number required to compose a FAST corner.
		for i := range 9 {
			p := circleOffsets[(start+i)&15]
			pix := int(f.Img.Pix[(y+p[1])*f.Img.Stride+x+p[0]])

			if pix <= bright {
				brighter = false
			}
			if pix >= dark {
				darker = false
			}

			if !brighter && !darker {
				break
			}
		}

		if brighter || darker {
			return true
		}
	}

	return false
}

// computeScore computes the maximum threshold for which the point would still
// satisfy the FAST-9 condition. We can efficiently approximate that score,
// by examining every 9-pixel arc and taking the weakest contrast within the arc.
func (f *FAST) computeScore(x, y int) int {
	center := int(f.Img.Pix[y*f.Img.Stride+x])
	best := 0

	for start := range 16 {
		minBright := 255
		minDark := 255

		for i := range 9 {
			p := circleOffsets[(start+i)&15]
			pix := int(f.Img.Pix[(y+p[1])*f.Img.Stride+x+p[0]])

			bright := pix - center
			dark := center - pix

			if bright < minBright {
				minBright = bright
			}
			if dark < minDark {
				minDark = dark
			}
		}

		if minBright > best {
			best = minBright
		}
		if minDark > best {
			best = minDark
		}
	}

	return best
}

// nonMaxSuppression role is to disregard the weak keypoints from the detected corners set.
// Because FAST commonly detects several adjacent pixels belonging to the same corner,
// we keep only the strongest keypoint in a 3×3 neighborhood, based on the score
// computed by summing up the absolute brightness difference.
func (f *FAST) nonMaxSuppression(keypoints []Keypoint) []Keypoint {
	bounds := f.Img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	scores := make([]int, width*height)

	for _, kp := range keypoints {
		scores[kp.Y*width+kp.X] = kp.Score
	}

	result := make([]Keypoint, 0, len(keypoints))

	for _, kp := range keypoints {
		keep := true

		for dy := -1; dy <= 1 && keep; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if dx == 0 && dy == 0 {
					continue
				}

				if scores[(kp.Y+dy)*width+kp.X+dx] > kp.Score {
					keep = false
					break
				}
			}
		}

		if keep {
			result = append(result, kp)
		}
	}

	return result
}
