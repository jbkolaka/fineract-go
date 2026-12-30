package util

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

const (
	DispositionAttachment = "attachment"
	DispositionInline     = "inline"
)

type StreamResponseData struct {
	Stream          io.ReadCloser
	Type            string
	FileName        string
	DispositionType string
}

func WriteStreamResponse(w http.ResponseWriter, content StreamResponseData) (err error) {
	if content.Stream == nil {
		return fmt.Errorf("stream response has no content stream")
	}
	defer func() {
		err = errors.Join(err, content.Stream.Close())
	}()
	disposition, err := ContentDisposition(content.DispositionType, content.FileName)
	if err != nil {
		return err
	}

	if content.Type != "" {
		w.Header().Set("Content-Type", content.Type)
	}
	if disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
	_, err = io.Copy(w, content.Stream)
	return err
}

func ContentDisposition(disposition, fileName string) (string, error) {
	disposition = strings.TrimSpace(disposition)
	if disposition == "" {
		return "", nil
	}
	if disposition != DispositionAttachment && disposition != DispositionInline {
		return "", fmt.Errorf("unsupported content disposition %q", disposition)
	}
	if strings.ContainsAny(fileName, "\r\n") {
		return "", fmt.Errorf("content disposition filename contains a line break")
	}
	if fileName == "" {
		return disposition, nil
	}
	formatted := mime.FormatMediaType(disposition, map[string]string{"filename": fileName})
	if formatted == "" {
		return "", fmt.Errorf("invalid content disposition filename")
	}
	return formatted, nil
}
