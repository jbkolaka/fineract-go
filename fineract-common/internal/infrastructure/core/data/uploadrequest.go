package data

import "io"

// UploadRequest is a multipart upload request.
type UploadRequest struct {
	UploadedInputStream io.Reader `json:"-"`
	UploadedFile        string    `json:"-"`
	FileDetail          string    `json:"-"`
	UriInfo             string    `json:"-"`
	BodyPart            string    `json:"-"`
	Locale              string    `json:"locale"`
	DateFormat          string    `json:"dateFormat"`
}

func (r *UploadRequest) UploadedInputStreamValue() io.Reader {
	return r.UploadedInputStream
}

func (r *UploadRequest) SetUploadedInputStream(uploadedInputStream io.Reader) {
	r.UploadedInputStream = uploadedInputStream
}

func (r *UploadRequest) LocaleValue() string {
	return r.Locale
}

func (r *UploadRequest) SetLocale(locale string) {
	r.Locale = locale
}

func (r *UploadRequest) DateFormatValue() string {
	return r.DateFormat
}

func (r *UploadRequest) SetDateFormat(dateFormat string) {
	r.DateFormat = dateFormat
}
