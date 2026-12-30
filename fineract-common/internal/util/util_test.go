package util

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type loopState struct{ iteration int }

func TestLoopGuard(t *testing.T) {
	state := &loopState{}
	err := RunSafeDoWhileLoop(3, state, func(s *loopState) bool { return s.iteration < 3 }, func(s *loopState) {
		s.iteration++
	})
	if err != nil || state.iteration != 3 {
		t.Fatalf("do-while result: state=%d err=%v", state.iteration, err)
	}
	state.iteration = 0
	err = RunSafeDoWhileLoop(2, state, func(*loopState) bool { return true }, func(s *loopState) {
		s.iteration++
	})
	if err == nil || !strings.Contains(err.Error(), "Loop exceeded 2 iterations") || state.iteration != 2 {
		t.Fatalf("unbounded do-while result: state=%d err=%v", state.iteration, err)
	}
}

func TestSafeWhileAndDoWhileExecutionCounts(t *testing.T) {
	state := &loopState{}
	if err := RunSafeWhileLoop(3, state, func(s *loopState) bool { return s.iteration < 2 }, func(s *loopState) {
		s.iteration++
	}); err != nil || state.iteration != 2 {
		t.Fatalf("while result: state=%d err=%v", state.iteration, err)
	}
	state.iteration = 0
	if err := RunSafeDoWhileLoop(1, state, func(*loopState) bool { return false }, func(s *loopState) {
		s.iteration++
	}); err != nil || state.iteration != 1 {
		t.Fatalf("do-while should execute at least once: state=%d err=%v", state.iteration, err)
	}
}

func TestFoldAndMergeMapsOfLists(t *testing.T) {
	if got := FoldLeft([]int{1, 2, 3}, 0, func(acc, value int) int { return acc + value }); got != 6 {
		t.Fatalf("FoldLeft got %d, want 6", got)
	}
	merged := MergeMapsOfLists(
		map[string][]int{"a": {1, 2}},
		map[string][]int{"a": {3}, "b": {4}},
	)
	if !reflect.DeepEqual(merged, map[string][]int{"a": {1, 2, 3}, "b": {4}}) {
		t.Fatalf("unexpected merged maps: %#v", merged)
	}
	merged["a"][0] = 9
	if got := MergeMapsOfLists(map[string][]int{"a": {1}})["a"][0]; got != 1 {
		t.Fatalf("result should not alias the input slice, got %d", got)
	}
}

type trackingReadCloser struct {
	io.Reader
	closed bool
}

func (s *trackingReadCloser) Close() error {
	s.closed = true
	return nil
}

func TestWriteStreamResponse(t *testing.T) {
	stream := &trackingReadCloser{Reader: strings.NewReader("report")}
	recorder := httptest.NewRecorder()
	err := WriteStreamResponse(recorder, StreamResponseData{
		Stream: stream, Type: "text/plain", FileName: "report.txt", DispositionType: DispositionAttachment,
	})
	if err != nil {
		t.Fatal(err)
	}
	if recorder.Body.String() != "report" || recorder.Header().Get("Content-Type") != "text/plain" ||
		!strings.Contains(recorder.Header().Get("Content-Disposition"), "filename=report.txt") {
		t.Fatalf("unexpected streamed response: headers=%v body=%q", recorder.Header(), recorder.Body.String())
	}
	if !stream.closed {
		t.Fatal("stream was not closed")
	}
}

type failingResponseWriter struct{ header http.Header }

func (w *failingResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}
func (*failingResponseWriter) WriteHeader(int) {}
func (*failingResponseWriter) Write([]byte) (int, error) {
	return 0, errors.New("client disconnected")
}

func TestWriteStreamResponseClosesOnFailure(t *testing.T) {
	stream := &trackingReadCloser{Reader: strings.NewReader("report")}
	err := WriteStreamResponse(&failingResponseWriter{}, StreamResponseData{Stream: stream})
	if err == nil || !stream.closed {
		t.Fatalf("expected copy error and closed stream, got err=%v closed=%t", err, stream.closed)
	}
}

func TestContentDispositionRejectsInvalidInputs(t *testing.T) {
	if _, err := ContentDisposition("attachment\r\nX-Injected: yes", "file.txt"); err == nil {
		t.Fatal("invalid disposition should be rejected")
	}
	if _, err := ContentDisposition(DispositionAttachment, "bad\r\nname"); err == nil {
		t.Fatal("invalid filename should be rejected")
	}
}
