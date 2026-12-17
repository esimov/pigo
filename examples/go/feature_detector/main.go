package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/font/gofont"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	ini "github.com/esimov/pigo/examples/go"
	pigo "github.com/esimov/pigo/pkg"
	"github.com/esimov/pigo/pkg/detector/orb"
	"github.com/fogleman/gg"
	"github.com/nfnt/resize"
	"github.com/pion/mediadevices"
	_ "github.com/pion/mediadevices/pkg/driver/camera" // This is required to register camera adapter
	"github.com/pion/mediadevices/pkg/io/video"
	"github.com/pion/mediadevices/pkg/prop"
)

const (
	windowWidth  = 1280
	windowHeight = 720
	frameWidth   = 1024
	frameHeight  = 576
)

var (
	c         *ini.Constructor
	media     video.Reader
	fast      *orb.FAST
	queryImg  *image.Gray
	trainImg  *image.Gray
	queryFAST *orb.FAST
	trainFAST *orb.FAST
	srcImg    paint.ImageOp
	accuracy  float64
)

func main() {
	var source = flag.String("src", "", "Source image")

	log.SetFlags(0)
	flag.Usage = func() {
		flag.PrintDefaults()
	}
	flag.Parse()

	if len(*source) == 0 {
		log.Fatal("Usage: go run main.go -src <source_img>")
	}

	src, err := readImage(*source)
	if err != nil {
		log.Fatalf("failed reading the source image: %v", err)
	}

	resizeImg := resize.Resize(200, 0, src, resize.Lanczos3)

	srcImg = paint.NewImageOp(resizeImg)

	queryImg = image.NewGray(resizeImg.Bounds())
	draw.Draw(queryImg, queryImg.Bounds(), resizeImg, resizeImg.Bounds().Min, draw.Src)

	fast = orb.NewFAST(orb.Options{
		PyramidLevels: 4,
		MaxFeatures:   500,
		ScaleFactor:   1.8,
		CellSize:      32,
	})

	classifier := pigo.UnpackCascade()

	mediaStream, err := mediadevices.GetUserMedia(mediadevices.MediaStreamConstraints{
		Video: func(c *mediadevices.MediaTrackConstraints) {
			c.Width = prop.Int(frameWidth)
			c.Height = prop.Int(frameHeight)
		},
	})
	if err != nil {
		log.Fatalf("failed to detect user media: %v", err)
	}

	imgCtx := gg.NewContext(frameWidth, frameHeight)
	c, err = ini.NewConstructor(imgCtx, classifier, nil, nil)
	if err != nil {
		log.Fatalf("failed to instantiate constructor: %v", err)
	}

	// since we're trying to access the raw data, we need to cast Track to its real type, *mediadevices.VideoTrack
	videoTrack := mediaStream.GetVideoTracks()[0].(*mediadevices.VideoTrack)
	defer videoTrack.Close()

	media = videoTrack.NewReader(false)

	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("DEMO - ORB feature detection & description"),
			app.Size(unit.Dp(windowWidth), unit.Dp(windowHeight)),
			app.MinSize(unit.Dp(windowWidth), unit.Dp(windowHeight)),
			app.MaxSize(unit.Dp(windowWidth), unit.Dp(windowHeight)),
		)

		// Center window to the middle of the screen
		w.Perform(system.ActionCenter)

		if err := run(w); err != nil {
			log.Fatal(err)
		}

		os.Exit(0)
	}()

	app.Main()
}

func run(w *app.Window) error {
	var ops op.Ops

	th := material.NewTheme()
	th.Shaper = text.NewShaper(
		text.WithCollection(gofont.Collection()))

	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			accuracy = 0
			var result *orb.HomographyResult
			var matches []orb.Match

			// This graphics context is used for managing the rendering state.
			gtx := app.NewContext(&ops, e)

			frame, release, err := media.Read()
			if err != nil {
				return fmt.Errorf("error encountered reading video frame: %w", err)
			}

			if img, ok := frame.(*image.YCbCr); ok {
				scaleX := float64(frameWidth) / float64(img.Bounds().Dx())
				scaleY := float64(frameHeight) / float64(img.Bounds().Dy())

				c.ImgCtx.Push()
				c.ImgCtx.Scale(scaleX, scaleY)
				c.ImgCtx.DrawImage(frame, 0, 0)

				c.DetectAndDraw(img)

				ctxImg := c.ImgCtx.Image()
				trainImg = image.NewGray(ctxImg.Bounds())
				draw.Draw(trainImg, trainImg.Bounds(), ctxImg, ctxImg.Bounds().Min, draw.Src)

				// now := time.Now()
				result, matches = computeHomography(fast, queryImg, trainImg)

				// duration := time.Since(now)
				// fmt.Println(duration.Seconds(), result)

				c.ImgCtx.Pop()
			}
			release()

			capture := paint.NewImageOp(c.ImgCtx.Image())
			capture.Add(gtx.Ops)

			layout.Stack{}.Layout(gtx,
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					layout.Flex{
						Axis: layout.Horizontal,
					}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							paint.FillShape(gtx.Ops, color.NRGBA{A: 255}, clip.Rect{
								Max: image.Point{gtx.Constraints.Max.X, gtx.Constraints.Max.Y},
							}.Op())
							paint.FillShape(gtx.Ops, color.NRGBA{R: 255, G: 255, B: 255, A: 127},
								clip.Stroke{
									Path: clip.Rect{Max: image.Point{
										X: srcImg.Size().X,
										Y: srcImg.Size().Y,
									}}.Path(),
									Width: 0.5,
								}.Op(),
							)

							return widget.Image{
								Src: srcImg,
								Fit: widget.Unscaled,
							}.Layout(gtx)
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return widget.Image{
									Src: capture,
									Fit: widget.Fill,
								}.Layout(gtx)
							})
						}),
					)
					return layout.Dimensions{Size: gtx.Constraints.Max}
				}),

				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					if result != nil {
						if _, ok := normalizeHomography(result.Homography); ok {
							var path clip.Path

							frameSize := capture.Size()
							widgetSize := f32.Pt(
								float32(gtx.Constraints.Max.X)-float32(srcImg.Size().X),
								float32(gtx.Constraints.Max.Y),
							)

							sx := float32(widgetSize.X) / float32(frameSize.X)
							sy := float32(widgetSize.Y) / float32(frameSize.Y)
							scale := min(sx, sy)

							offset := f32.Point{}

							// Center the scaled image.
							offset.X = (float32(widgetSize.X) - float32(frameSize.X)*scale) / 2
							offset.Y = (float32(widgetSize.Y) - float32(frameSize.Y)*scale) / 2

							leftOffset := float32(srcImg.Size().X) // width of the query image

							for idx, m := range matches {
								q := queryFAST.Keypoints[m.QueryIdx]
								t := trainFAST.Keypoints[m.TrainIdx]

								// Transform train point into the covered capture coordinate system.
								tx := float32(t.X)*scale + offset.X + leftOffset
								ty := float32(t.Y)*scale + offset.Y

								p1 := f32.Pt(float32(q.X), float32(q.Y))
								p2 := f32.Pt(float32(tx), float32(ty))

								path.Begin(gtx.Ops)

								color := matchColorFromIndex(idx)
								drawLine(&path, p1, p2, 1)

								paint.FillShape(gtx.Ops, color,
									clip.Outline{Path: path.End()}.Op())

								drawCircle(gtx, p1, 5, 2, color)
								drawCircle(gtx, p2, 5, 2, color)
							}

							corners, err := projectCorners(result.Homography, queryImg)
							if err != nil {
								fmt.Printf("failed projecting the query image corners: %v", err)
							}

							path.Begin(gtx.Ops)

							// Transform the train points into the captured image coordinate system
							points := make([]f32.Point, 4)
							for i := range corners {
								p1 := f32.Pt(
									float32(corners[i].X)*scale+offset.X+leftOffset,
									float32(corners[i].Y)*scale+offset.Y,
								)
								p2 := f32.Pt(
									float32(corners[(i+1)%len(points)].X)*scale+offset.X+leftOffset,
									float32(corners[(i+1)%len(points)].Y)*scale+offset.Y,
								)

								drawLine(&path, p1, p2, 1.5)
							}

							paint.FillShape(gtx.Ops, color.NRGBA{G: 255, A: 255},
								clip.Outline{Path: path.End()}.Op())
						}
					}

					if len(result.Inliers) > 0 && len(matches) > 0 {
						inliers := len(result.Inliers)
						totalMatches := len(matches)
						accuracy = float64(inliers) / float64(totalMatches) * 100

						op.Offset(image.Pt(srcImg.Size().X+20, 20)).Add(gtx.Ops)
						layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							m := material.Label(th, unit.Sp(22), fmt.Sprintf("Match percentage: %.2f%%", accuracy))
							m.Color = color.NRGBA{R: 255, G: 255, B: 255, A: 255}

							return m.Layout(gtx)
						})
					}

					return layout.Dimensions{Size: gtx.Constraints.Max}
				}),
			)

			for {
				event, ok := gtx.Event(
					key.Filter{Name: key.NameEscape},
					key.Filter{Name: key.Name("S")},
				)
				if !ok {
					break
				}
				switch event := event.(type) {
				case key.Event:
					if event.State == key.Press {
						switch event.Name {
						case key.NameEscape:
							w.Perform(system.ActionClose)
							return nil
						case key.Name("S"):
							c.ShowFaceDet = !c.ShowFaceDet
						}
					}
				}
			}

			// Pass the drawing operations to the GPU.
			e.Frame(gtx.Ops)

			// Redraw the window immediately.
			gtx.Execute(op.InvalidateCmd{})
		}
	}
}

func computeHomography(fast *orb.FAST, queryImg, trainImg *image.Gray) (*orb.HomographyResult, []orb.Match) {
	queryFAST, _ = fast.Compute(queryImg)
	trainFAST, _ = fast.Compute(trainImg)

	query := queryFAST.Descriptors()
	train := trainFAST.Descriptors()

	forward := orb.MatchDescriptors(query, train, 64)
	reverse := orb.MatchDescriptors(train, query, 64)

	matches := orb.CrossCheckMatch(forward, reverse)

	correspondences := orb.BuildCorrespondences(queryFAST.Features, trainFAST.Features, matches)

	result, ok := orb.ComputeHomography(
		orb.HomographyOptions{
			Iterations:            500,
			ReprojectionThreshold: 5.0,
			MinInliers:            5,
		},
		correspondences,
	)
	if !ok {
		return &orb.HomographyResult{}, nil
	}

	return &result, matches
}

func readImage(src string) (image.Image, error) {
	fileTypes := []string{".jpg", ".jpeg", ".png"}
	ext := filepath.Ext(strings.ToLower(src))

	if !slices.Contains(fileTypes, ext) {
		return nil, fmt.Errorf("file type not supported: %s", ext)
	}

	file, err := os.Open(src)
	if err != nil {
		return nil, fmt.Errorf("failed to open the source image: %w", err)
	}

	defer func() {
		if err := file.Close(); err != nil {
			log.Fatal("Error closing the file")
		}
	}()

	res, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return res, nil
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

// projectCorners projects the homography transformed corners of the query image.
func projectCorners(h orb.Homography, queryImg image.Image) ([]image.Point, error) {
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
		projected[i] = image.Pt(int(p.X), int(p.Y))
	}

	return projected, nil
}

// matchColorFromIndex reproduces OpenCV’s default per-match coloring.
// OpenCV uses a simple hash of the match index into RGB.
func matchColorFromIndex(idx int) color.NRGBA {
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

	return color.NRGBA{r, g, b, 255}
}

// drawLine draws a normalized clip path segment from pointA to pointB.
func drawLine(p *clip.Path, p1, p2 f32.Point, width float32) {
	n := normal(p1, p2, width)

	p.MoveTo(p1.Add(n))
	p.LineTo(p2.Add(n))
	p.LineTo(p2.Sub(n))
	p.LineTo(p1.Sub(n))
	p.Close()
}

func drawCircle(ctx layout.Context, pt f32.Point, radius int, strokeWidth float32, color color.NRGBA) {
	circle := clip.Ellipse{
		Min: image.Pt(pt.Round().X-radius, pt.Round().Y-radius),
		Max: image.Pt(pt.Round().X+radius, pt.Round().Y+radius),
	}.Path(ctx.Ops)

	stroke := clip.Stroke{
		Path:  circle,
		Width: strokeWidth,
	}.Op()

	defer stroke.Push(ctx.Ops).Pop()
	paint.ColorOp{Color: color}.Add(ctx.Ops)
	paint.PaintOp{}.Add(ctx.Ops)
}

// Calculate the scaled normal vector.
func normal(a, b f32.Point, w float32) f32.Point {
	dir := b.Sub(a)
	dir.X, dir.Y = dir.Y, -dir.X
	d := math.Hypot(float64(dir.X), float64(dir.Y))
	if math.Abs(d) < 1e-5 {
		return f32.Point{}
	}

	return dir.Mul(w / float32(d))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
