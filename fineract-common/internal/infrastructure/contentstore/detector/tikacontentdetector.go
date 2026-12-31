package detector

import (
	"bufio"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	contentstoreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/exception"
)

const (
	octetStreamMimeType = "application/octet-stream"
	plainTextMimeType   = "text/plain"
	sniffLength         = 512
)

// TikaContentDetector implements ContentDetector using the Go standard library
// MIME detection (net/http and mime). It is the Go replacement for the Java
// Apache Tika based detector.
type TikaContentDetector struct{}

func NewTikaContentDetector() *TikaContentDetector {
	return &TikaContentDetector{}
}

var _ ContentDetector = (*TikaContentDetector)(nil)

func (d *TikaContentDetector) Detect(ctx *ContentDetectorContext) (*ContentDetectorContext, error) {
	if ctx == nil {
		return nil, contentstoreexception.NewContentDetectorException(
			errors.New("Could not run detection, because required arguments were missing."))
	}

	if ctx.InputStream != nil && !ctx.InputStreamEnabled {
		log.Printf("warn: Input stream provided, but not explicitly enabled for detection. This operation is potentially making the input stream unusable, especially with HTTP multipart streams. Input stream will be ignored!")
	}

	if ctx.InputStream != nil && ctx.InputStreamEnabled {
		is, ok := ctx.InputStream.(*bufio.Reader)
		if !ok {
			is = bufio.NewReader(ctx.InputStream)
		}

		head, err := is.Peek(sniffLength)
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, contentstoreexception.NewContentDetectorException(err)
		}

		mimeType := normalizeMimeType(http.DetectContentType(head))

		// Signatures of some formats are generic (plain text, octet stream),
		// so fall back to the file name when it has a more specific type.
		if ctx.FileName != "" && (mimeType == octetStreamMimeType || mimeType == plainTextMimeType) {
			if byName := mimeTypeFromFileName(ctx.FileName); byName != "" && byName != mimeType {
				mimeType = byName
			}
		}

		extension := extensionFor(mimeType, ctx.FileName)
		return ctx.CloneWithStream(is, mimeType, extension, strings.TrimPrefix(extension, ".")), nil
	}

	if ctx.FileName != "" {
		mimeType := mimeTypeFromFileName(ctx.FileName)
		if mimeType == "" {
			mimeType = octetStreamMimeType
		}
		extension := extensionFor(mimeType, ctx.FileName)
		return ctx.CloneWithMetadata(mimeType, extension, strings.TrimPrefix(extension, ".")), nil
	}

	return nil, contentstoreexception.NewContentDetectorException(
		errors.New("Could not run detection, because required arguments were missing."))
}

func normalizeMimeType(value string) string {
	if mediaType, _, err := mime.ParseMediaType(value); err == nil {
		return strings.ToLower(mediaType)
	}
	return strings.ToLower(strings.TrimSpace(value))
}

func mimeTypeFromFileName(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	if ext == "" {
		return ""
	}
	if value := mime.TypeByExtension(ext); value != "" {
		return normalizeMimeType(value)
	}
	return ""
}

func extensionFor(mimeType, fileName string) string {
	if fileName != "" {
		if fromName := mimeTypeFromFileName(fileName); fromName == mimeType {
			return strings.ToLower(filepath.Ext(fileName))
		}
	}
	extensions, err := mime.ExtensionsByType(mimeType)
	if err == nil && len(extensions) > 0 {
		return strings.ToLower(extensions[0])
	}
	return ".bin"
}
