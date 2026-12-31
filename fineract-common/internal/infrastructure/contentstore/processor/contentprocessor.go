package processor

import (
	"io"

	contentstoreutil "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/util"
)

// BeanNameExecutor is the DI registration name for the content processor executor.
const BeanNameExecutor = "contentProcessorExecutor"

// ContentProcessor processes a content stream.
type ContentProcessor interface {
	Process(ctx *ContentProcessorContext) (*ContentProcessorContext, error)
}

// ContentProcessorFunc is a function adapter for ContentProcessor.
type ContentProcessorFunc func(ctx *ContentProcessorContext) (*ContentProcessorContext, error)

func (f ContentProcessorFunc) Process(ctx *ContentProcessorContext) (*ContentProcessorContext, error) {
	return f(ctx)
}

// Apply is a no-op by default, matching the Java default method.
func Apply(cp ContentProcessor) {
	// do nothing by default
}

// ProcessWithStream is a helper that wraps a raw stream in a context and
// processes it, matching the Java default process(InputStream) method.
func ProcessWithStream(cp ContentProcessor, is io.Reader) (*ContentProcessorContext, error) {
	return cp.Process(NewContentProcessorContext(is))
}

// ProcessWithStreamAndParameters wraps a raw stream and parameters in a context
// and processes it, matching the Java default process(InputStream, Map) method.
func ProcessWithStreamAndParameters(cp ContentProcessor, is io.Reader, parameters map[string]interface{}) (*ContentProcessorContext, error) {
	return cp.Process(NewContentProcessorContextWithParameters(is, parameters))
}

// Then composes this processor with the next one, matching the Java default
// then(ContentProcessor) method.
func Then(cp ContentProcessor, next ContentProcessor) ContentProcessor {
	return ContentProcessorFunc(func(ctx *ContentProcessorContext) (*ContentProcessorContext, error) {
		result, err := cp.Process(ctx)
		if err != nil {
			return nil, err
		}
		return next.Process(result)
	})
}

// InputOutputStreamConsumer consumes an input stream and writes to an output
// stream, matching the Java InputOutputStreamConsumer functional interface.
type InputOutputStreamConsumer = contentstoreutil.InputOutputStreamConsumer

// OutputStreamConsumer consumes an output stream, matching the Java
// OutputStreamConsumer functional interface.
type OutputStreamConsumer = contentstoreutil.OutputStreamConsumer
