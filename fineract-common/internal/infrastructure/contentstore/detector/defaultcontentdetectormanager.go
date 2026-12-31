package detector

// DefaultContentDetectorManager implements ContentDetectorManager by delegating
// to the TikaContentDetector.
type DefaultContentDetectorManager struct {
	tikaContentDetector *TikaContentDetector
}

func NewDefaultContentDetectorManager(tikaContentDetector *TikaContentDetector) *DefaultContentDetectorManager {
	return &DefaultContentDetectorManager{tikaContentDetector: tikaContentDetector}
}

var _ ContentDetectorManager = (*DefaultContentDetectorManager)(nil)

func (m *DefaultContentDetectorManager) Detect(ctx *ContentDetectorContext) (*ContentDetectorContext, error) {
	return m.tikaContentDetector.Detect(ctx)
}
