package processor

import (
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
	contentpipeutil "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/util"
	"encoding/base64"
	"io"
)

// Base64EncodeParamBufferSize is the parameter name for the buffer size.
const Base64EncodeParamBufferSize = "base64.encode.buffer-size"

// Base64EncoderContentProcessor encodes content as base64.
type Base64EncoderContentProcessor struct {
	pipe       *contentpipeutil.ContentPipe
	properties *finconfig.FineractProperties
}

func NewBase64EncoderContentProcessor(pipe *contentpipeutil.ContentPipe, properties *finconfig.FineractProperties) *Base64EncoderContentProcessor {
	return &Base64EncoderContentProcessor{pipe: pipe, properties: properties}
}

var _ ContentProcessor = (*Base64EncoderContentProcessor)(nil)

func (p *Base64EncoderContentProcessor) Process(ctx *ContentProcessorContext) (*ContentProcessorContext, error) {
	bufferSize := p.bufferSize(ctx)
	pipedInputStream := p.pipe.PipeWithInput(ctx.InputStream, func(in io.Reader, out io.Writer) error {
		encoder := base64.NewEncoder(base64.StdEncoding, out)
		defer encoder.Close()
		return p.pipe.Write(in, encoder, make([]byte, bufferSize))
	})
	return ctx.Clone(pipedInputStream), nil
}

func (p *Base64EncoderContentProcessor) bufferSize(ctx *ContentProcessorContext) int {
	if val := ctx.GetParameter(Base64EncodeParamBufferSize); val != nil {
		if size, ok := val.(int); ok {
			return size
		}
	}
	if defaultBufferSize := p.properties.Content.DefaultBufferSize; defaultBufferSize != nil {
		return int(*defaultBufferSize)
	}
	return 8192
}
