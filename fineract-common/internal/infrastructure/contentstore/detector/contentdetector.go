package detector

// ContentDetector detects content metadata (mime type, extension, format).
type ContentDetector interface {
	Detect(ctx *ContentDetectorContext) (*ContentDetectorContext, error)
}
