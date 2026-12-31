package coredomain

// Base64EncodedImage holds a base64-encoded image and its file extension.
type Base64EncodedImage struct {
	Base64EncodedString string
	FileExtension       string
}

func NewBase64EncodedImage(base64EncodedString, fileExtension string) *Base64EncodedImage {
	return &Base64EncodedImage{
		Base64EncodedString: base64EncodedString,
		FileExtension:       fileExtension,
	}
}
