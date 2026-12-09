package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	_ "image/png"
	"math"
	"os"
	"time"

	"github.com/esimov/pigo/pkg/detector/orb"
)

func main() {
	input1, err := os.Open("box.png")
	if err != nil {
		panic(err)
	}
	defer input1.Close()

	input2, err := os.Open("box_in_scene.png")
	if err != nil {
		panic(err)
	}
	defer input2.Close()

	img1, _, err := image.Decode(input1)
	if err != nil {
		panic(err)
	}

	img2, _, err := image.Decode(input2)
	if err != nil {
		panic(err)
	}

	queryImg := image.NewGray(img1.Bounds())
	draw.Draw(queryImg, queryImg.Bounds(), img1, img1.Bounds().Min, draw.Src)

	trainImg := image.NewGray(img2.Bounds())
	draw.Draw(trainImg, trainImg.Bounds(), img2, img2.Bounds().Min, draw.Src)

	now := time.Now()

	fast := orb.NewFAST(orb.DefaultOptions())

	queryFAST, _ := fast.Compute(queryImg)
	trainFAST, _ := fast.Compute(trainImg)

	query := queryFAST.Descriptors()
	train := trainFAST.Descriptors()

	forward := orb.MatchDescriptors(query, train, 64)
	reverse := orb.MatchDescriptors(train, query, 64)

	matches := orb.CrossCheckMatch(forward, reverse)

	correspondences := orb.BuildCorrespondences(queryFAST.Features, trainFAST.Features, matches)

	result, ok := orb.ComputeHomography(
		orb.HomographyOptions{
			Iterations:            1000,
			ReprojectionThreshold: 5.0,
			MinInliers:            5,
		},
		correspondences,
	)
	if !ok {
		fmt.Println("RANSAC failed")
		return
	}

	fmt.Printf("Result:%+v\n", result)

	fmt.Println("query keypoints:", len(queryFAST.Keypoints))
	fmt.Println("train keypoints:", len(trainFAST.Keypoints))

	fmt.Println("query descriptors:", len(query))
	fmt.Println("train descriptors:", len(train))

	fmt.Println("forward matches:", len(forward))
	fmt.Println("reverse matches:", len(reverse))
	fmt.Println("cross-check matches:", len(matches))
	fmt.Println("correspondences:", len(correspondences))
	fmt.Println("inliers: ", len(result.Inliers))

	duration := time.Since(now)
	fmt.Println("Duration:", duration.Seconds())

	if h, ok := normalizeHomography(result.Homography); ok {
		err = drawMatches(img1, img2, queryFAST.Keypoints, trainFAST.Keypoints, matches, h, "out.png")
		if err != nil {
			panic(err)
		}
	}
}

func drawMatches(
	queryImg, trainImg image.Image,
	queryKps, trainKps []orb.Keypoint,
	matches []orb.Match,
	h orb.Homography,
	outPath string,
) error {
	// Side-by-side canvas
	qBounds := queryImg.Bounds()
	tBounds := trainImg.Bounds()
	canvas := image.NewRGBA(image.Rect(0, 0, qBounds.Dx()+tBounds.Dx(), max(qBounds.Dy(), tBounds.Dy())))

	// Draw the two images
	draw.Draw(canvas, qBounds, queryImg, qBounds.Min, draw.Src)
	draw.Draw(canvas, tBounds.Add(image.Pt(qBounds.Dx(), 0)), trainImg, tBounds.Min, draw.Src)

	offset := qBounds.Dx()

	for idx, m := range matches {
		color := matchColorFromIndex(idx)
		q := queryKps[m.QueryIdx]
		t := trainKps[m.TrainIdx]
		drawLine(canvas,
			image.Pt(q.X, q.Y),
			image.Pt(t.X+offset, t.Y),
			2,
			color)
		drawCircle(canvas, image.Pt(q.X, q.Y), 4, color)
		drawCircle(canvas, image.Pt(t.X+offset, t.Y), 4, color)
	}

	projected, err := transformCorners(h, queryImg, offset)
	if err != nil {
		return fmt.Errorf("corner transformation error: %w", err)
	}

	// Draw the projected quadrilateral (red)
	red := color.RGBA{255, 0, 0, 255}
	for i := 0; i < 4; i++ {
		drawLine(canvas, projected[i], projected[(i+1)%4], 4, red)
	}

	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, canvas)
}

func normalizeHomography(h orb.Homography) (orb.Homography, bool) {
	scale := h[2][2]
	if math.Abs(scale) < 1e-10 {
		// Fall back to the largest absolute value in the matrix
		scale = 0
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if math.Abs(h[i][j]) > math.Abs(scale) {
					scale = h[i][j]
				}
			}
		}
		if math.Abs(scale) < 1e-10 {
			return h, false
		}
	}

	var out orb.Homography
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			out[i][j] = h[i][j] / scale
		}
	}
	return out, true
}

func transformCorners(h orb.Homography, queryImg image.Image, offset int) ([]image.Point, error) {
	width, height := queryImg.Bounds().Dx(), queryImg.Bounds().Dy()

	// Project the four corners of the query image
	corners := []orb.Point{
		{X: 0, Y: 0},
		{X: float64(width - 1), Y: 0},
		{X: float64(width - 1), Y: float64(height - 1)},
		{X: 0, Y: float64(height - 1)},
	}

	projected := make([]image.Point, 4)
	for i, c := range corners {
		p, ok := h.Transform(c)
		if !ok {
			return nil, fmt.Errorf("corner %d projected to infinity", i)
		}
		projected[i] = image.Pt(int(math.Round(p.X))+offset, int(math.Round(p.Y)))
	}

	return projected, nil
}

// Simple Bresenham line drawer with variable width.
func drawLine(img *image.RGBA, a, b image.Point, width int, c color.Color) {
	if width < 1 {
		width = 1
	}

	// Direction vector
	dx := float64(b.X - a.X)
	dy := float64(b.Y - a.Y)
	length := math.Hypot(dx, dy)

	// Unit perpendicular vector
	px := -dy / length
	py := dx / length

	half := float64(width-1) / 2.0

	// Draw width parallel lines
	for i := 0; i < width; i++ {
		offset := float64(i) - half
		ox := int(math.Round(px * offset))
		oy := int(math.Round(py * offset))

		p1 := image.Pt(a.X+ox, a.Y+oy)
		p2 := image.Pt(b.X+ox, b.Y+oy)

		dx := abs(p2.X - p1.X)
		dy := abs(p2.Y - p1.Y)
		sx, sy := 1, 1
		if p1.X > p2.X {
			sx = -1
		}
		if p1.Y > p2.Y {
			sy = -1
		}
		err := dx - dy

		for {
			if p1.In(img.Bounds()) {
				img.Set(p1.X, p1.Y, c)
			}

			if p1.X == p2.X && p1.Y == p2.Y {
				break
			}
			e2 := 2 * err
			if e2 > -dy {
				err -= dy
				p1.X += sx
			}
			if e2 < dx {
				err += dx
				p1.Y += sy
			}
		}
	}
}

func drawCircle(img *image.RGBA, p image.Point, r int, c color.Color) {
	rSquare := r * r

	for dx := -r; dx < r; dx++ {
		for dy := -r; dy < r; dy++ {
			squareDist := dx*dx + dy*dy
			if squareDist <= rSquare && image.Pt(p.X, p.Y).In(img.Bounds()) {
				img.Set(p.X+dx, p.Y+dy, c)
			}
		}
	}
}

// matchColorFromIndex reproduces OpenCV’s default per-match coloring.
// OpenCV uses a simple hash of the match index into RGB.
func matchColorFromIndex(idx int) color.RGBA {
	// Same idea as OpenCV’s internal coloring (deterministic, well-spread hues)
	h := uint32(idx * 2654435761)
	r := uint8(h & 0xFF)
	g := uint8((h >> 8) & 0xFF)
	b := uint8((h >> 16) & 0xFF)

	// Avoid very dark colors (OpenCV does a similar clamp)
	if r < 60 && g < 60 && b < 60 {
		r += 100
		g += 100
		b += 100
	}
	return color.RGBA{r, g, b, 255}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
