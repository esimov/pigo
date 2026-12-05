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

	opts := orb.Options{
		PyramidLevels: 8,
		MaxFeatures:   500,
		ScaleFactor:   1.4,
		CellSize:      32,
	}
	now := time.Now()
	queryFAST, _ := orb.ComputeFAST(queryImg, opts)
	trainFAST, _ := orb.ComputeFAST(trainImg, opts)

	query := queryFAST.Descriptors()
	train := trainFAST.Descriptors()

	for _, maxDist := range []int{64, 80, 96, 112, 128} {
		forward := orb.MatchDescriptors(query, train, maxDist)
		reverse := orb.MatchDescriptors(train, query, maxDist)
		checked := orb.CrossCheckMatches(forward, reverse)

		fmt.Printf(
			"maxDist=%d forward=%d reverse=%d crossCheck=%d\n",
			maxDist,
			len(forward),
			len(reverse),
			len(checked),
		)
	}

	forward := orb.MatchDescriptors(query, train, 64)
	reverse := orb.MatchDescriptors(train, query, 64)

	matches := orb.CrossCheckMatches(forward, reverse)

	correspondences := orb.BuildCorrespondences(queryFAST.Features, trainFAST.Features, matches)

	result, ok := orb.NewRANSAC(
		orb.RANSACOptions{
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

	if h, ok := NormalizeHomography(result.Homography); ok {
		err = drawMatches(queryImg, trainImg, queryFAST.Keypoints, trainFAST.Keypoints, matches, h, "out.png")
		if err != nil {
			panic(err)
		}
	}
}

func drawMatches(
	queryImg, trainImg *image.Gray,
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

	// Draw matches (green lines)
	green := color.RGBA{0, 255, 0, 255}
	for _, m := range matches {
		q := queryKps[m.QueryIdx]
		t := trainKps[m.TrainIdx]
		drawLine(canvas,
			image.Pt(q.X, q.Y),
			image.Pt(t.X+offset, t.Y),
			green)
	}

	// Project the four corners of the query image
	corners := []orb.Point{
		{0, 0},
		{float64(qBounds.Dx() - 1), 0},
		{float64(qBounds.Dx() - 1), float64(qBounds.Dy() - 1)},
		{0, float64(qBounds.Dy() - 1)},
	}

	projected := make([]image.Point, 4)
	for i, c := range corners {
		p, ok := h.Transform(c)
		if !ok {
			return fmt.Errorf("corner %d projected to infinity", i)
		}
		projected[i] = image.Pt(int(math.Round(p.X))+offset, int(math.Round(p.Y)))
	}

	// Draw the projected quadrilateral (red)
	red := color.RGBA{255, 0, 0, 255}
	for i := 0; i < 4; i++ {
		drawLine(canvas, projected[i], projected[(i+1)%4], red)
	}

	// Save
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, canvas)
}

func NormalizeHomography(h orb.Homography) (orb.Homography, bool) {
	// Prefer H[2][2] == 1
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

// Simple Bresenham line drawer
func drawLine(img *image.RGBA, a, b image.Point, c color.Color) {
	dx := abs(b.X - a.X)
	dy := abs(b.Y - a.Y)
	sx, sy := 1, 1
	if a.X > b.X {
		sx = -1
	}
	if a.Y > b.Y {
		sy = -1
	}
	err := dx - dy

	for {
		if image.Pt(a.X, a.Y).In(img.Bounds()) {
			img.Set(a.X, a.Y, c)
		}
		if a.X == b.X && a.Y == b.Y {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			a.X += sx
		}
		if e2 < dx {
			err += dx
			a.Y += sy
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
