package main

import (
	"flag"
	"log"
	"runtime"
	"strings"

	// User-defind modules go here:
	"github.com/kevfo/photomosaic_generator/photo"
	"github.com/kevfo/photomosaic_generator/setup"
)

func main() {
	imageFolder := flag.String("images", "./images", "The path to the directory on your machine containing the images you want to generate a photomosaic with.")
	numWorkers := flag.Int("workers", runtime.NumCPU(), "The number of CPU cores to use while making photomosaics.")
	tileSize := flag.Int("tile", 20, "The size of the tiles you want to use to create the photomosaic.")
	target := flag.String("target", "target.png", "The name of the photo you wish to generate a photomosaic of.")
	flag.Parse()

	// Validate the target image - to see if the target image to make a photomosaic of is a .png or a .jpg file:
	imageName := strings.ToLower(strings.TrimSpace(*target))
	if !strings.HasSuffix(imageName, "png") || !strings.HasSuffix(imageName, "jpg") || !strings.HasSuffix(imageName, "jpeg") {
		log.Fatalln("Target image must be a .jpg, .jpeg, or a .png file")
	}

	// Initialize setup.RGBValues here:
	log.Println("Reading in the images now...")
	err := setup.InitializeImageMap(*imageFolder, *numWorkers)
	if err != nil {
		log.Fatalf("Unable to initialize the image map: %v", err)
	}

	// Make the photomosaic here:
	log.Println("Generating the photomosaic now...")
	mosaic, err := photo.GenerateMosaic(*target, *tileSize, *numWorkers)
	if err != nil {
		log.Fatalf("Unable to generate the mosaic: %v", err)
	}

	mosaicName := photo.GenerateImageName()

	photo.WriteImage(mosaic, mosaicName)
}
