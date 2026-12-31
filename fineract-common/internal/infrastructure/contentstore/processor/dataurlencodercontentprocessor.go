package processor

import (
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
	contentpipeutil "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/util"
	"io"
)

const (
	DataURLEncodeParamBufferSize  = "dataurl.encode.param.buffer-size"
	DataURLEncodeParamContentType = "dataurl.encode.param.content-type"
	DataURLEncodeParamEncoding    = "dataurl.encode.param.encoding"
)

// DataUrlEncoderContentProcessor encodes content as a data URL stream.
type DataUrlEncoderContentProcessor struct {
	pipe       *contentpipeutil.ContentPipe
	properties *finconfig.FineractProperties
}

func NewDataUrlEncoderContentProcessor(pipe *contentpipeutil.ContentPipe, properties *finconfig.FineractProperties) *DataUrlEncoderContentProcessor {
	return &DataUrlEncoderContentProcessor{pipe: pipe, properties: properties}
}

var _ ContentProcessor = (*DataUrlEncoderContentProcessor)(nil)

func (p *DataUrlEncoderContentProcessor) Process(ctx *ContentProcessorContext) (*ContentProcessorContext, error) {
	bufferSize := p.bufferSize(ctx)
	contentType := p.stringParam(ctx, DataURLEncodeParamContentType, "text/plain")
	encoding := p.stringParam(ctx, DataURLEncodeParamEncoding, "charset=US-ASCII")

	pipedInputStream := p.pipe.PipeWithInput(ctx.InputStream, func(in io.Reader, out io.Writer) error {
		return p.pipe.Write(NewDataUrlEncoderInputStream(in, contentType, encoding), out, make([]byte, bufferSize))
	})
	return ctx.Clone(pipedInputStream), nil
}

func (p *DataUrlEncoderContentProcessor) bufferSize(ctx *ContentProcessorContext) int {
	if val := ctx.GetParameter(DataURLEncodeParamBufferSize); val != nil {
		if size, ok := val.(int); ok {
			return size
		}
	}
	if defaultBufferSize := p.properties.Content.DefaultBufferSize; defaultBufferSize != nil {
		return int(*defaultBufferSize)
	}
	return 8192
}

func (p *DataUrlEncoderContentProcessor) stringParam(ctx *ContentProcessorContext, key, defaultValue string) string {
	if val := ctx.GetParameter(key); val != nil {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return defaultValue
}

// DataUrlEncoderInputStream serves a data URL prefix followed by the content.
type DataUrlEncoderInputStream struct {
	in          io.Reader
	prefix      []byte
	prefixIndex int
}

func NewDataUrlEncoderInputStream(in io.Reader, contentType, encoding string) *DataUrlEncoderInputStream {
	prefix := "data:" + contentType + ";" + encoding + ","
	return &DataUrlEncoderInputStream{in: in, prefix: []byte(prefix)}
}

func (s *DataUrlEncoderInputStream) isPrefixConsumed() bool {
	return s.prefixIndex >= len(s.prefix)
}

func (s *DataUrlEncoderInputStream) Read(p []byte) (int, error) {
	if s.isPrefixConsumed() {
		return s.in.Read(p)
	}

	availableInPrefix := len(s.prefix) - s.prefixIndex
	bytesToCopyFromPrefix := min(len(p), availableInPrefix)

	copy(p[:bytesToCopyFromPrefix], s.prefix[s.prefixIndex:])
	s.prefixIndex += bytesToCopyFromPrefix

	if bytesToCopyFromPrefix == len(p) {
		return len(p), nil
	}

	bytesReadFromStream, err := s.in.Read(p[bytesToCopyFromPrefix:])
	if err != nil && err != io.EOF {
		return bytesToCopyFromPrefix, err
	}
	if bytesReadFromStream == 0 && err == io.EOF {
		return bytesToCopyFromPrefix, nil
	}

	return bytesToCopyFromPrefix + bytesReadFromStream, err
}
