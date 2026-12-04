package main

import (
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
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
		ScaleFactor:   1.2,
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

	duration := time.Since(now)
	fmt.Println("Duration:", duration.Seconds())

	fmt.Printf("RANSAC ok=%v\n", ok)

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
}
