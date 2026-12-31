package processor

import (
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
	contentpipeutil "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/util"
	"encoding/base64"
	"io"
)

// Base64DecodeParamBufferSize is the parameter name for the buffer size.
const Base64DecodeParamBufferSize = "base64.decode.buffer-size"

// Base64DecoderContentProcessor decodes base64-encoded content.
type Base64DecoderContentProcessor struct {
	pipe       *contentpipeutil.ContentPipe
	properties *finconfig.FineractProperties
}

func NewBase64DecoderContentProcessor(pipe *contentpipeutil.ContentPipe, properties *finconfig.FineractProperties) *Base64DecoderContentProcessor {
	return &Base64DecoderContentProcessor{pipe: pipe, properties: properties}
}

var _ ContentProcessor = (*Base64DecoderContentProcessor)(nil)

func (p *Base64DecoderContentProcessor) Process(ctx *ContentProcessorContext) (*ContentProcessorContext, error) {
	bufferSize := p.bufferSize(ctx)
	pipedInputStream := p.pipe.PipeWithInput(ctx.InputStream, func(in io.Reader, out io.Writer) error {
		decoder := base64.NewDecoder(base64.StdEncoding, in)
		return p.pipe.Write(decoder, out, make([]byte, bufferSize))
	})
	return ctx.Clone(pipedInputStream), nil
}

func (p *Base64DecoderContentProcessor) bufferSize(ctx *ContentProcessorContext) int {
	if val := ctx.GetParameter(Base64DecodeParamBufferSize); val != nil {
		if size, ok := val.(int); ok {
			return size
		}
	}
	if defaultBufferSize := p.properties.Content.DefaultBufferSize; defaultBufferSize != nil {
		return int(*defaultBufferSize)
	}
	return 8192
}
