package data

// S3CredentialsData holds the S3 credentials.
type S3CredentialsData struct {
	BucketName string `json:"bucketName"`
	AccessKey  string `json:"accessKey"`
	SecretKey  string `json:"secretKey"`
}
