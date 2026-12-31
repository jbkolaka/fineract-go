package detector

// ContentDetectorManager detects content metadata.
type ContentDetectorManager interface {
	Detect(ctx *ContentDetectorContext) (*ContentDetectorContext, error)
}
