package util

import (
	"io"

	contentconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/config"
	contentstoreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/exception"
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// OutputStreamConsumer consumes an output stream.
type OutputStreamConsumer func(output io.Writer) error

// InputOutputStreamConsumer consumes an input stream and writes to an output stream.
type InputOutputStreamConsumer func(input io.Reader, output io.Writer) error

// ContentPipe pipes content between streams, running the consumer in a worker.
type ContentPipe struct {
	executor   *contentconfig.ExecutorService
	properties *finconfig.FineractProperties
}

func NewContentPipe(executor *contentconfig.ExecutorService, properties *finconfig.FineractProperties) *ContentPipe {
	return &ContentPipe{executor: executor, properties: properties}
}

// Pipe runs the output stream consumer in a worker and returns a reader for its
// output.
func (p *ContentPipe) Pipe(consumer OutputStreamConsumer) io.Reader {
	pr, pw := io.Pipe()

	future := newFuture(func() error {
		defer pw.Close()
		if err := consumer(pw); err != nil {
			return contentstoreexception.NewContentProcessorExceptionFromError(err)
		}
		return nil
	})

	return newFutureReader(pr, future)
}

// Pipe runs the input/output consumer in a worker and returns a reader for its
// output.
func (p *ContentPipe) PipeWithInput(inputStream io.Reader, consumer InputOutputStreamConsumer) io.Reader {
	pr, pw := io.Pipe()

	future := newFuture(func() error {
		defer pw.Close()
		if closer, ok := inputStream.(io.Closer); ok {
			defer closer.Close()
		}
		if err := consumer(inputStream, pw); err != nil {
			return contentstoreexception.NewContentProcessorExceptionFromError(err)
		}
		return nil
	})

	return newFutureReader(pr, future)
}

// Write copies from is to os using the given buffer.
func (p *ContentPipe) Write(is io.Reader, os io.Writer, buffer []byte) error {
	for {
		n, err := is.Read(buffer)
		if n > 0 {
			if _, werr := os.Write(buffer[:n]); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (p *ContentPipe) bufferSize() int {
	if defaultBufferSize := p.properties.Content.DefaultBufferSize; defaultBufferSize != nil {
		return int(*defaultBufferSize)
	}
	return 8192
}

// futureReader is a reader that surfaces errors from the worker goroutine.
type futureReader struct {
	delegate io.ReadCloser
	future   *Future
}

func newFutureReader(delegate io.ReadCloser, future *Future) *futureReader {
	return &futureReader{delegate: delegate, future: future}
}

func (r *futureReader) Read(b []byte) (int, error) {
	if err := r.checkError(); err != nil {
		return 0, err
	}
	n, err := r.delegate.Read(b)
	if checkErr := r.checkError(); checkErr != nil {
		return 0, checkErr
	}
	return n, err
}

func (r *futureReader) Close() error {
	err := r.delegate.Close()
	r.future.Cancel()
	return err
}

func (r *futureReader) checkError() error {
	if r.future.Done() {
		return r.future.Err()
	}
	return nil
}

// Future tracks the result of the worker goroutine.
type Future struct {
	done chan struct{}
	err  error
}

func newFuture(fn func() error) *Future {
	f := &Future{done: make(chan struct{})}
	go func() {
		f.err = fn()
		close(f.done)
	}()
	return f
}

func (f *Future) Done() bool {
	select {
	case <-f.done:
		return true
	default:
		return false
	}
}

func (f *Future) Err() error {
	return f.err
}

func (f *Future) Cancel() {
	// Go has no cooperative cancellation; a real implementation would pass a
	// context and check it in the worker.
}
