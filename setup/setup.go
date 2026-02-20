package setup

import (
	// Packages for decoding and working with images:
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"sync"

	// Packages for walking directories
	"io/fs"
	"path/filepath"
)

// Module-level variables
var RGBValues sync.Map

const BackPressure = 100

// Driver functions
func InitializeImageMap(imageDir string, numWorkers int) error {
	var wg sync.WaitGroup
	images := make(chan string, BackPressure)

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go processImg(images, &wg)
	}

	err := filepath.WalkDir(imageDir, func(imgPath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if !d.IsDir() && isValidExtension(imgPath) {
			toSend := imgPath
			images <- toSend
		}
		return nil
	})

	close(images)
	wg.Wait()

	if err != nil {
		return err
	}
	return nil
}

// For concurrency's sake:
func processImg(imagePaths <-chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	for path := range imagePaths {
		openedImg, err := LoadImage(path)
		if err != nil {
			continue
		}
		rgbVal := CalculateRGBValue(openedImg)
		RGBValues.Store(path, rgbVal)
	}
}

// Private functions
//
// These are basically functions that I wrote for that `worker` function.

// Returns an image.Image instance for the sake of the next item in the setup process: generating average RGB
// values for each image.
func LoadImage(imagePath string) (image.Image, error) {
	imgFile, err := os.Open(imagePath)
	if err != nil {
		return nil, err
	}
	defer imgFile.Close()

	img, _, err := image.Decode(imgFile)
	if err != nil {
		return nil, err
	}
	return img, nil
}

// Calculates the average RGB value for an image
func CalculateRGBValue(img image.Image) [3]uint32 {
	imgBounds, toReturn := img.Bounds(), [3]uint32{0, 0, 0}
	totalPixels := imgBounds.Dx() * imgBounds.Dy()
	if totalPixels <= 0 {
		return toReturn
	}

	for x := imgBounds.Min.X; x < imgBounds.Max.X; x++ {
		for y := imgBounds.Min.Y; y < imgBounds.Max.Y; y++ {
			point := img.At(x, y)
			r, g, b, _ := point.RGBA()

			toReturn[0] += r
			toReturn[1] += g
			toReturn[2] += b
		}
	}

	toReturn[0] = (toReturn[0] / uint32(totalPixels)) >> 8
	toReturn[1] = (toReturn[1] / uint32(totalPixels)) >> 8
	toReturn[2] = (toReturn[2] / uint32(totalPixels)) >> 8
	return toReturn
}

// Checks to see if an image is a png, jpg, or jpeg
func isValidExtension(imagePath string) bool {
	extension := filepath.Ext(imagePath)
	switch extension {
	case ".jpg", ".jpeg", ".png":
		return true
	}
	return false
}
