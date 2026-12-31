package processor

import (
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
	contentpipeutil "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/util"
	"io"
	"strings"
)

const (
	DataURLDecodeResultContentType = "dataurl.decode.result.content-type"
	DataURLDecodeResultEncoding    = "dataurl.decode.result.encoding"
	DataURLDecodeParamBufferSize   = "dataurl.decode.param.buffer-size"
)

// DataUrlDecoderContentProcessor decodes a data URL stream.
type DataUrlDecoderContentProcessor struct {
	pipe       *contentpipeutil.ContentPipe
	properties *finconfig.FineractProperties
}

func NewDataUrlDecoderContentProcessor(pipe *contentpipeutil.ContentPipe, properties *finconfig.FineractProperties) *DataUrlDecoderContentProcessor {
	return &DataUrlDecoderContentProcessor{pipe: pipe, properties: properties}
}

var _ ContentProcessor = (*DataUrlDecoderContentProcessor)(nil)

func (p *DataUrlDecoderContentProcessor) Process(ctx *ContentProcessorContext) (*ContentProcessorContext, error) {
	bufferSize := p.bufferSize(ctx)
	pipedInputStream := p.pipe.PipeWithInput(ctx.InputStream, func(in io.Reader, out io.Writer) error {
		dataUrlIn := NewDataUrlInputStream(in)

		contentType, err := dataUrlIn.ContentType()
		if err != nil {
			return err
		}
		encoding, err := dataUrlIn.Encoding()
		if err != nil {
			return err
		}
		ctx.SetResult(DataURLDecodeResultContentType, contentType)
		ctx.SetResult(DataURLDecodeResultEncoding, encoding)

		return p.pipe.Write(dataUrlIn, out, make([]byte, bufferSize))
	})
	return ctx.Clone(pipedInputStream), nil
}

// DataUrlInputStream parses a data URL header and then serves the content.
type DataUrlInputStream struct {
	in          io.Reader
	contentType string
	encoding    string
	headerDone  bool
}

const (
	defaultMediaType = "text/plain;charset=US-ASCII"
	encodingBase64   = "base64"
	encodingURL      = "urlencoded"
	metaPart         = "data:"
)

func NewDataUrlInputStream(in io.Reader) *DataUrlInputStream {
	return &DataUrlInputStream{in: in}
}

func (s *DataUrlInputStream) readHeaderProcessed() error {
	if s.headerDone {
		return nil
	}

	var headerBuf strings.Builder
	buf := make([]byte, 1)
	for {
		n, err := s.in.Read(buf)
		if err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		if buf[0] == ',' {
			break
		}
		headerBuf.WriteByte(buf[0])
	}

	s.parseHeader(headerBuf.String())
	s.headerDone = true
	return nil
}

func (s *DataUrlInputStream) parseHeader(header string) {
	if !strings.HasPrefix(header, metaPart) {
		s.contentType = defaultMediaType
		s.encoding = encodingURL
		return
	}

	meta := header[len(metaPart):]

	if strings.HasSuffix(meta, ";"+encodingBase64) {
		s.encoding = encodingBase64
		meta = meta[:len(meta)-len(encodingBase64)-1]
	} else {
		s.encoding = encodingURL
	}

	if meta == "" {
		s.contentType = defaultMediaType
	} else {
		s.contentType = meta
	}
}

func (s *DataUrlInputStream) ContentType() (string, error) {
	if err := s.readHeaderProcessed(); err != nil {
		return "", err
	}
	return s.contentType, nil
}

func (s *DataUrlInputStream) Encoding() (string, error) {
	if err := s.readHeaderProcessed(); err != nil {
		return "", err
	}
	return s.encoding, nil
}

func (s *DataUrlInputStream) Read(p []byte) (int, error) {
	if err := s.readHeaderProcessed(); err != nil {
		return 0, err
	}
	return s.in.Read(p)
}


func (p *DataUrlDecoderContentProcessor) bufferSize(ctx *ContentProcessorContext) int {
	if defaultBufferSize := p.properties.Content.DefaultBufferSize; defaultBufferSize != nil {
		return int(*defaultBufferSize)
	}
	return 8192
}
