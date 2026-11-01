package workflows

import (
	"context"
	"errors"
	"image"
	stdDraw "image/draw"
	"image/jpeg"
	"image/png"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"

	webp "github.com/HugoSmits86/nativewebp"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/worker"
	"github.com/cschleiden/go-workflows/workflow"

	"golang.org/x/image/draw"

	"github.com/nerdynz/datastore"
	imageMetadata "github.com/nerdynz/skeleton/rpc/image"
)

var store *datastore.Datastore

// Queue keeps skeleton's jobs apart from any other app sharing the same workflow tables (scribe runs on
// the default queue against the same database). activities inherit the workflow's queue.
const Queue workflow.Queue = "skeleton"

func InitImageProcessingWorkflow(b backend.Backend, ds *datastore.Datastore) {
	store = ds
	ctx := context.Background()
	go runWorker(ctx, b)
}

func ImageProcessingWorkflow(ctx workflow.Context, imageUlid string, siteUlid string) error {
	img, err := workflow.ExecuteActivity[*imageMetadata.Image](ctx, workflow.DefaultActivityOptions, LoadDatabaseImage, imageUlid, siteUlid).Get(ctx)
	if err != nil {
		return err
	}

	_, err = workflow.ExecuteActivity[string](ctx, workflow.DefaultActivityOptions, CropImage, img, MediaSizeMobile).Get(ctx)
	if err != nil {
		return err
	}
	_, err = workflow.ExecuteActivity[string](ctx, workflow.DefaultActivityOptions, CropImage, img, MediaSizeTablet).Get(ctx)
	if err != nil {
		return err
	}
	_, err = workflow.ExecuteActivity[string](ctx, workflow.DefaultActivityOptions, CropImage, img, MediaSizeDesktop).Get(ctx)
	if err != nil {
		return err
	}
	_, err = workflow.ExecuteActivity[string](ctx, workflow.DefaultActivityOptions, CropImage, img, MediaSizeWidescreen).Get(ctx)
	if err != nil {
		return err
	}
	_, err = workflow.ExecuteActivity[string](ctx, workflow.DefaultActivityOptions, CropImage, img, MediaSizeFullHD).Get(ctx)
	if err != nil {
		return err
	}

	return nil
}

func LoadDatabaseImage(ctx context.Context, imageulid string, siteUlid string) (*imageMetadata.Image, error) {
	ctx = context.WithValue(ctx, "site_ulid", siteUlid)
	imageHelper := imageMetadata.NewImageHelper(store)
	image, err := imageHelper.Load(ctx, imageulid)
	if err != nil {
		return nil, err
	}
	slog.Info("Loaded image", "image", image)
	return image, nil
}

// enum for media size
type MediaSize int

const (
	MediaSizeMobile     MediaSize = 1024 //"mobile"     // up to 768px
	MediaSizeTablet     MediaSize = 1216 //"tablet"     // 769px to 1023px
	MediaSizeDesktop    MediaSize = 1600 //"desktop"    // 1024px to 1215px
	MediaSizeWidescreen MediaSize = 1920 //"widescreen" // 1216px to 1407px
	MediaSizeFullHD     MediaSize = 2440 //"fullhd"     // 1408px and above
)

func (mediaSize MediaSize) String() string {
	switch mediaSize {
	case MediaSizeMobile:
		return "mobile"
	case MediaSizeTablet:
		return "tablet"
	case MediaSizeDesktop:
		return "desktop"
	case MediaSizeWidescreen:
		return "widescreen"
	case MediaSizeFullHD:
		return "fullhd"
	}
	return ""
}

func CropImage(ctx context.Context, imgMeta *imageMetadata.Image, mediaSize MediaSize) (string, error) {
	input, err := os.Open("./" + imgMeta.Image)
	if err != nil {
		return "", err
	}
	defer input.Close()

	// trans
	// check if the image is a jpeg, png or webp from the file extension
	if filepath.Ext(imgMeta.Image) != ".jpg" && filepath.Ext(imgMeta.Image) != ".jpeg" && filepath.Ext(imgMeta.Image) != ".png" { // && filepath.Ext(img.Image) != ".webp" {
		return "", errors.New("image is not a jpeg, png or webp")
	}

	var src image.Image

	if filepath.Ext(imgMeta.Image) == ".png" {
		src, err = png.Decode(input)
		if err != nil {
			return "", err
		}
	} else {
		src, err = jpeg.Decode(input)
		if err != nil {
			return "", err
		}
	}

	// Scale the source image using the scale stored on the image record
	srcBounds := src.Bounds()
	scaledWidth := int(float64(srcBounds.Dx()) * imgMeta.Scale)
	scaledHeight := int(float64(srcBounds.Dy()) * imgMeta.Scale)

	slog.Info("scaledWidth", "w", scaledWidth)
	slog.Info("scaledHeight", "h", scaledHeight)
	scaled := image.NewRGBA(image.Rect(0, 0, scaledWidth, scaledHeight))
	draw.NearestNeighbor.Scale(scaled, scaled.Rect, src, src.Bounds(), draw.Over, nil)

	canvas := image.NewRGBA(image.Rect(0, 0, int(math.Ceil(imgMeta.CropWidth)), int(math.Ceil(imgMeta.CropHeight))))

	stdDraw.Draw(canvas, canvas.Rect, scaled, image.Point{X: int(imgMeta.Left * -1), Y: int(imgMeta.Top * -1)}, stdDraw.Over)
	scaled = canvas
	// cropped := transform.Crop(scaled, rect)

	// Extract file extension and base name
	ext := filepath.Ext(imgMeta.Image)
	baseName := strings.TrimSuffix(imgMeta.Image, ext)

	newImagePath := baseName + "_" + mediaSize.String() + ".webp"

	output, err := os.Create("./" + newImagePath)
	if err != nil {
		slog.Error("err", "image", newImagePath, "err", err)
		return "", err
	}
	defer output.Close()

	slog.Info("encoding")
	err = webp.Encode(output, scaled, nil)
	if err != nil {
		slog.Error("err", "image", newImagePath, "err", err)
		return "", err
	}
	slog.Info("Processed image", "image", newImagePath)
	return newImagePath, nil
}

func LogFiles(ctx context.Context, filepath string) error {
	slog.Info("Saving file ", "filepath", filepath)
	return nil
}

func runWorker(ctx context.Context, mb backend.Backend) {
	opts := worker.DefaultOptions
	opts.WorkflowQueues = []workflow.Queue{Queue}
	opts.ActivityQueues = []workflow.Queue{Queue}
	w := worker.New(mb, &opts)

	w.RegisterWorkflow(ImageProcessingWorkflow)

	w.RegisterActivity(LoadDatabaseImage)
	w.RegisterActivity(CropImage)
	w.RegisterActivity(LogFiles)

	if err := w.Start(ctx); err != nil {
		panic("could not start worker")
	}
}
