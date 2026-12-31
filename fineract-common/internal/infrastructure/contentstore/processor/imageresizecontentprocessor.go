package processor

import (
	contentpipeutil "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/util"
	"image"
	"image/gif"
	_ "image/gif"
	"image/jpeg"
	_ "image/jpeg"
	"image/png"
	_ "image/png"
	"io"
	"regexp"
	"strings"

	contentstoreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/exception"
)

const (
	ImageResizeParamMaxWidth  = "image.resize.max-width"
	ImageResizeParamMaxHeight = "image.resize.max-height"
	ImageResizeParamFormat    = "image.resize.format"
)

var validImageFormats = regexp.MustCompile(`(?i)^(gif|jpg|jpeg|png)$`)

// ImageResizeContentProcessor resizes images.
type ImageResizeContentProcessor struct {
	pipe *contentpipeutil.ContentPipe
}

func NewImageResizeContentProcessor(pipe *contentpipeutil.ContentPipe) *ImageResizeContentProcessor {
	return &ImageResizeContentProcessor{pipe: pipe}
}

var _ ContentProcessor = (*ImageResizeContentProcessor)(nil)

func (p *ImageResizeContentProcessor) Process(ctx *ContentProcessorContext) (*ContentProcessorContext, error) {
	maxWidth, ok := ctx.GetParameter(ImageResizeParamMaxWidth).(int)
	if !ok {
		return nil, contentstoreexception.NewContentProcessorException("Missing max width parameter")
	}
	maxHeight, ok := ctx.GetParameter(ImageResizeParamMaxHeight).(int)
	if !ok {
		return nil, contentstoreexception.NewContentProcessorException("Missing max height parameter")
	}
	format := "jpg"
	if val, ok := ctx.GetParameter(ImageResizeParamFormat).(string); ok {
		format = val
	}

	if !validImageFormats.MatchString(format) {
		return nil, contentstoreexception.NewContentProcessorException(
			"Wrong image format parameter: " + format)
	}

	pipedInputStream := p.pipe.PipeWithInput(ctx.InputStream, func(in io.Reader, out io.Writer) error {
		img, _, err := image.Decode(in)
		if err != nil {
			return contentstoreexception.NewContentProcessorException(err.Error())
		}

		resized := resize(img, maxWidth, maxHeight)
		switch strings.ToLower(format) {
		case "jpg", "jpeg":
			return jpeg.Encode(out, resized, nil)
		case "png":
			return png.Encode(out, resized)
		case "gif":
			return gif.Encode(out, resized, nil)
		default:
			return contentstoreexception.NewContentProcessorException("Unsupported image format: " + format)
		}
	})
	return ctx.Clone(pipedInputStream), nil
}

func resize(img image.Image, targetWidth, targetHeight int) image.Image {
	bounds := img.Bounds()
	originalWidth := bounds.Dx()
	originalHeight := bounds.Dy()

	subsampleX := max(1, originalWidth/targetWidth)
	subsampleY := max(1, originalHeight/targetHeight)
	subsampling := max(subsampleX, subsampleY)

	if subsampling <= 1 {
		return img
	}

	resizedWidth := originalWidth / subsampling
	resizedHeight := originalHeight / subsampling
	dst := image.NewRGBA(image.Rect(0, 0, resizedWidth, resizedHeight))
	for y := 0; y < resizedHeight; y++ {
		for x := 0; x < resizedWidth; x++ {
			dst.Set(x, y, img.At(bounds.Min.X+x*subsampling, bounds.Min.Y+y*subsampling))
		}
	}
	return dst
}
