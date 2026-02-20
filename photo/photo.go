// A package i made to house all functions and constants that have to do with
// the creation of the actual photomosaic itself.

package photo

import (
	"fmt"
	"image"
	basedraw "image/draw"
	"image/png"
	"math"
	"os"
	"sync"
	"time"

	// For access to the RGBValues sync.Map:
	"github.com/kevfo/photomosaic_generator/setup"
	"golang.org/x/image/draw"
)

// Since we'll only have one painter writing to the canvas (i.e., the photomosaic)
const NumPainters = 1

// This struct will be sent to the tiles channel for the painter
// to work with
type imageData struct {
	x, y     int
	tileSize int
	img      image.Image
}

func GenerateMosaic(targetImage string, tileSize int, numWorkers int) (image.Image, error) {
	loadedImage, err := setup.LoadImage(targetImage)
	if err != nil {
		return nil, fmt.Errorf("could not load in the target image.")
	}

	targetRGBA := toRGBAPointer(loadedImage)
	canvasImage := createTemplateImage(loadedImage, tileSize)
	imgBounds := canvasImage.Bounds()
	canvas := toRGBAPointer(canvasImage)

	tilePool := make(chan imageData, setup.BackPressure)
	matchedTiles := make(chan imageData)
	var painterWg, matcherWg sync.WaitGroup

	// Initialize our workers here:
	painterWg.Add(1)
	go painter(canvas, matchedTiles, &painterWg)
	for i := 0; i < numWorkers; i++ {
		matcherWg.Add(1)
		go tileConstructor(tilePool, matchedTiles, &matcherWg)
	}

	for x := imgBounds.Min.X; x < imgBounds.Max.X; x += tileSize {
		for y := imgBounds.Min.Y; y < imgBounds.Max.Y; y += tileSize {
			crop := image.Rect(x, y, x+tileSize, y+tileSize)
			tile := targetRGBA.SubImage(crop)
			tileInfo := imageData{x: x, y: y, img: tile, tileSize: tileSize}
			tilePool <- tileInfo
		}
	}

	go func() {
		close(tilePool)
		matcherWg.Wait()
		close(matchedTiles)
	}()
	painterWg.Wait()

	return canvas, nil
}

// Given an image and a name in the form of a string, write it out to a
// file
func WriteImage(img image.Image, fileName string) error {
	result, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer result.Close()

	err = png.Encode(result, img)
	if err != nil {
		return err
	}
	return nil
}

// Generates an image name - it's going to be something along the lines of:
// result_on_YYYY-MM-DD.png
func GenerateImageName() string {
	today := time.Now().Format("2006-01-02")
	dateString := fmt.Sprintf("result_on_%s.png", today)
	return dateString
}

// Goroutines for concurrency

// The goroutine for tile matching:
func tileConstructor(tiles <-chan imageData, results chan<- imageData, wg *sync.WaitGroup) {
	defer wg.Done()

	for info := range tiles {
		closest := findClosestMatch(info.img)
		closestImage, err := setup.LoadImage(closest)
		if err != nil {
			continue
		}
		closestImage = resizeImage(closestImage, info.tileSize)

		results <- imageData{img: closestImage, x: info.x, y: info.y, tileSize: info.tileSize}
	}
}

// The sole go-routine for image writing
func painter(canvas *image.RGBA, tiles <-chan imageData, wg *sync.WaitGroup) {
	defer wg.Done()

	for tile := range tiles {
		targetRegion := image.Rect(tile.x, tile.y, tile.x+tile.tileSize, tile.y+tile.tileSize)
		sourcePoint := tile.img.Bounds().Min

		basedraw.Draw(canvas, targetRegion, tile.img, sourcePoint, draw.Src)
	}
}

// === Private helper functions ===

func findClosestMatch(targetTile image.Image) string {
	nearest, targetRGB := math.Inf(1), setup.CalculateRGBValue(targetTile)
	var chosen string

	setup.RGBValues.Range(func(key, value any) bool {
		tileRGB, ok := value.([3]uint32)
		if !ok {
			return false
		}

		dist := calculateDistance(targetRGB, tileRGB)
		if dist < nearest {
			nearest = dist
			likeliest, ok := key.(string)
			if !ok {
				return false
			}
			chosen = likeliest
		}
		return true
	})

	return chosen
}

func resizeImage(oriImage image.Image, tileSize int) image.Image {
	toReturn := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))

	draw.BiLinear.Scale(toReturn, toReturn.Bounds(), oriImage, oriImage.Bounds(), draw.Over, nil)
	return toReturn
}

func createTemplateImage(oriImage image.Image, tileSize int) image.Image {
	imgBounds := oriImage.Bounds()
	width := (imgBounds.Dx() / tileSize) * tileSize
	height := (imgBounds.Dy() / tileSize) * tileSize

	newImg := image.NewRGBA(image.Rect(0, 0, width, height))
	return newImg
}

func calculateDistance(v1, v2 [3]uint32) float64 {
	d1 := float64(v2[0]) - float64(v1[0])
	d2 := float64(v2[1]) - float64(v1[1])
	d3 := float64(v2[2]) - float64(v1[2])

	return math.Sqrt(d1*d1 + d2*d2 + d3*d3)
}

func toRGBAPointer(item image.Image) *image.RGBA {
	bounds := item.Bounds()
	toReturn := image.NewRGBA(bounds)
	draw.Draw(toReturn, bounds, item, bounds.Min, draw.Src)
	return toReturn
}
