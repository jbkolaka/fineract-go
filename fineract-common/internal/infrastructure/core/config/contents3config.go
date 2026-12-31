package config

// ContentS3Config configures the S3 content store client.
//
// In Java this is a @Configuration with a @Bean conditional on
// fineract.content.s3.enabled. Go has no conditional bean annotations — only
// build the S3 client when the S3 content store is enabled.
type ContentS3Config struct{}

func NewContentS3Config() *ContentS3Config {
	return &ContentS3Config{}
}

// ContentS3Client builds the S3 client from the Fineract properties.
func (c *ContentS3Config) ContentS3Client(fineractProperties *FineractProperties) *S3Client {
	s3Properties := fineractProperties.Content.S3
	builder := NewS3ClientBuilder().
		CredentialsProvider(getCredentialProvider(s3Properties)).
		RequestChecksumCalculation(RequestChecksumCalculationWhenRequired)

	if s3Properties.Region != "" {
		builder.Region(RegionOf(s3Properties.Region))
	}
	if s3Properties.Endpoint != "" {
		builder.EndpointOverride(URI_parse(s3Properties.Endpoint)).
			ForcePathStyle(s3Properties.PathStyleAddressingEnabled != nil && *s3Properties.PathStyleAddressingEnabled)
	}

	return builder.Build()
}

func getCredentialProvider(s3Properties *FineractContentS3Properties) AWSCredentialsProvider {
	if s3Properties.AccessKey == "" || s3Properties.SecretKey == "" {
		return DefaultCredentialsProviderBuilder().Build()
	}
	return StaticCredentialsProviderCreate(AWSCredentialsBasicCreate(s3Properties.AccessKey, s3Properties.SecretKey))
}
