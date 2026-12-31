package policy

import (
	"bufio"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/detector"
	contentstoreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/exception"
)

const applicationOctetStreamValue = "application/octet-stream"

// MimeContentPolicy checks that the detected mime type matches the provided
// mime type.
type MimeContentPolicy struct {
	contentDetectorManager detector.ContentDetectorManager
}

func NewMimeContentPolicy(contentDetectorManager detector.ContentDetectorManager) *MimeContentPolicy {
	return &MimeContentPolicy{contentDetectorManager: contentDetectorManager}
}

var _ ContentPolicy = (*MimeContentPolicy)(nil)

func (p *MimeContentPolicy) Check(ctx *ContentPolicyContext) error {
	if ctx.InputStream != nil {
		// buffered, because the content might be inspected twice
		is := bufio.NewReader(ctx.InputStream)
		detected, err := p.detect(is, "")
		if err != nil {
			return err
		}

		// Some formats share their signature with a more general one (WebM is Matroska) or have none (JSON is plain
		// text), so the file name is needed to tell them apart. Content that is not recognized at all is never
		// accepted because of its name.
		if !strings.EqualFold(detected, ctx.MimeType) && detected != applicationOctetStreamValue {
			detected, err = p.detect(is, filepath.Base(ctx.Path))
			if err != nil {
				return err
			}
		}

		if !strings.EqualFold(detected, ctx.MimeType) {
			return contentstoreexception.NewContentPolicyException(
				fmt.Sprintf("Detected file type (%s), but mime type (%s) was provided. Mismatch!", detected, ctx.MimeType))
		}
	}
	return nil
}

func (p *MimeContentPolicy) detect(is *bufio.Reader, fileName string) (string, error) {
	result, err := p.contentDetectorManager.Detect(&detector.ContentDetectorContext{
		InputStream:        is,
		InputStreamEnabled: true,
		FileName:           fileName,
	})
	if err != nil {
		return "", err
	}
	return result.MimeType, nil
}
