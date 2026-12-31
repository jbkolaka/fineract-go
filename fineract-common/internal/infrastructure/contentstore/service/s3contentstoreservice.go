package service

import (
	"errors"
	"io"
	"log"
	"strings"

	contentstoredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/detector"
	contentstoreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/policy"
	contentstoreutil "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/util"
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// S3Client is a minimal S3 client interface.
type S3Client interface {
	GetObject(bucket, key string) (io.Reader, error)
	PutObject(bucket, key string, body io.Reader, mimeType string) error
	DeleteObject(bucket, key string) error
}

// TenantKeyRoot is the root key prefix for new objects.
const TenantKeyRoot = "tenants"

// S3ContentStoreService is an S3 based content store.
//
// In Java this is registered only when fineract.content.s3.enabled is true
// (@ConditionalOnProperty); in Go, gate the registration on your configuration
// flag.
type S3ContentStoreService struct {
	s3Client                S3Client
	pathSanitizer           contentstoreutil.ContentPathSanitizer
	downloadContentPolicy   *policy.DefaultDownloadContentPolicy
	preUploadContentPolicy  *policy.DefaultPreUploadContentPolicy
	postUploadContentPolicy *policy.DefaultPostUploadContentPolicy
	deleteContentPolicy     *policy.DefaultDeleteContentPolicy
	contentDetectorManager  detector.ContentDetectorManager
	properties              *finconfig.FineractProperties
}

func NewS3ContentStoreService(
	s3Client S3Client,
	pathSanitizer contentstoreutil.ContentPathSanitizer,
	downloadContentPolicy *policy.DefaultDownloadContentPolicy,
	preUploadContentPolicy *policy.DefaultPreUploadContentPolicy,
	postUploadContentPolicy *policy.DefaultPostUploadContentPolicy,
	deleteContentPolicy *policy.DefaultDeleteContentPolicy,
	contentDetectorManager detector.ContentDetectorManager,
	properties *finconfig.FineractProperties,
) *S3ContentStoreService {
	return &S3ContentStoreService{
		s3Client:                s3Client,
		pathSanitizer:           pathSanitizer,
		downloadContentPolicy:   downloadContentPolicy,
		preUploadContentPolicy:  preUploadContentPolicy,
		postUploadContentPolicy: postUploadContentPolicy,
		deleteContentPolicy:     deleteContentPolicy,
		contentDetectorManager:  contentDetectorManager,
		properties:              properties,
	}
}

var _ ContentStoreService = (*S3ContentStoreService)(nil)

func (s *S3ContentStoreService) Download(path string) (io.Reader, error) {
	if err := s.downloadContentPolicy.Check(&policy.ContentPolicyContext{Path: path}); err != nil {
		return nil, err
	}

	safePath, err := s.checkLocation(s.pathSanitizer.Sanitize(path))
	if err != nil {
		return nil, err
	}

	body, err := s.s3Client.GetObject(s.properties.Content.S3.BucketName, safePath)
	if err != nil {
		return nil, contentstoreexception.NewContentStoreException(err)
	}
	return body, nil
}

func (s *S3ContentStoreService) Upload(path string, is io.Reader, mimeType string) (string, error) {
	if path == "" {
		return "", errors.New("Path missing")
	}
	if is == nil {
		return "", errors.New("Data missing")
	}

	if err := s.preUploadContentPolicy.Check(&policy.ContentPolicyContext{Path: path, MimeType: mimeType}); err != nil {
		return "", err
	}

	safePath := s.pathSanitizer.Sanitize(path)
	if _, err := s.checkLocation(safePath); err != nil {
		return "", err
	}
	tenantPrefix, err := s.getTenantPrefix()
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(safePath, tenantPrefix) {
		safePath = tenantPrefix + safePath
	}

	if err := s.s3Client.PutObject(s.properties.Content.S3.BucketName, safePath, is, mimeType); err != nil {
		return "", contentstoreexception.NewContentStoreException(err)
	}

	// TODO: verify if this is working; maybe there is a better way (e.g. temporary storage on file system)
	downloaded, err := s.Download(safePath)
	if err != nil {
		return "", err
	}
	if err := s.postUploadContentPolicy.Check(&policy.ContentPolicyContext{
		Path:        path,
		InputStream: downloaded,
		MimeType:    mimeType,
	}); err != nil {
		log.Printf("warn: Delete file because it didn't comply with the post-upload policy check: %s - %s", safePath, err.Error())
		_ = s.Delete(safePath)
		return "", err
	}

	return safePath, nil
}

func (s *S3ContentStoreService) Delete(path string) error {
	if err := s.deleteContentPolicy.Check(&policy.ContentPolicyContext{Path: path}); err != nil {
		return err
	}

	safePath, err := s.checkLocation(s.pathSanitizer.Sanitize(path))
	if err != nil {
		return err
	}

	if err := s.s3Client.DeleteObject(s.properties.Content.S3.BucketName, safePath); err != nil {
		return contentstoreexception.NewContentStoreException(err)
	}
	return nil
}

func (s *S3ContentStoreService) getTenantPrefix() (string, error) {
	tenant := service.GetTenant()
	if tenant == nil {
		return "", contentstoreexception.NewContentStoreException(errors.New("No tenant is set for the current request"))
	}
	tenantIdentifier := tenant.TenantIdentifier
	if tenantIdentifier == "" || strings.TrimSpace(tenantIdentifier) == "" ||
		strings.Contains(tenantIdentifier, "/") || strings.Contains(tenantIdentifier, "\\") ||
		strings.Contains(tenantIdentifier, "..") {
		return "", contentstoreexception.NewContentStoreException(errors.New("Tenant identifier cannot be used as an object key prefix"))
	}
	return TenantKeyRoot + s.GetDelimiter() + tenantIdentifier + s.GetDelimiter(), nil
}

// checkLocation makes sure a location can only address objects of the current
// tenant (or objects stored without a tenant prefix).
func (s *S3ContentStoreService) checkLocation(location string) (string, error) {
	if strings.HasPrefix(location, "/") || location == ".." || strings.HasPrefix(location, "../") {
		return "", contentstoreexception.NewContentPolicyException("Invalid content location: " + location)
	}
	if strings.HasPrefix(location, TenantKeyRoot+s.GetDelimiter()) {
		tenantPrefix, err := s.getTenantPrefix()
		if err != nil {
			return "", err
		}
		if !strings.HasPrefix(location, tenantPrefix) {
			return "", contentstoreexception.NewContentPolicyException("Content location does not belong to the current tenant: " + location)
		}
	}
	return location, nil
}

func (s *S3ContentStoreService) GetType() contentstoredata.ContentStoreType {
	return contentstoredata.ContentStoreTypeS3
}

func (s *S3ContentStoreService) GetDelimiter() string {
	return Delimiter
}
