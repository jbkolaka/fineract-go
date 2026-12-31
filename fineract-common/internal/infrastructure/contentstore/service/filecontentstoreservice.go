package service

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	contentstoredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/detector"
	contentstoreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/policy"
	contentstoreutil "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/util"
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// FileContentStoreService is a file system based content store.
//
// In Java this is registered only when fineract.content.filesystem.enabled is
// true (@ConditionalOnProperty); in Go, gate the registration on your
// configuration flag.
type FileContentStoreService struct {
	pathSanitizer           contentstoreutil.ContentPathSanitizer
	pathRandomizer          contentstoreutil.ContentPathRandomizer
	downloadContentPolicy   *policy.DefaultDownloadContentPolicy
	preUploadContentPolicy  *policy.DefaultPreUploadContentPolicy
	postUploadContentPolicy *policy.DefaultPostUploadContentPolicy
	deleteContentPolicy     *policy.DefaultDeleteContentPolicy
	contentDetectorManager  detector.ContentDetectorManager
	properties              *finconfig.FineractProperties
}

func NewFileContentStoreService(
	pathSanitizer contentstoreutil.ContentPathSanitizer,
	pathRandomizer contentstoreutil.ContentPathRandomizer,
	downloadContentPolicy *policy.DefaultDownloadContentPolicy,
	preUploadContentPolicy *policy.DefaultPreUploadContentPolicy,
	postUploadContentPolicy *policy.DefaultPostUploadContentPolicy,
	deleteContentPolicy *policy.DefaultDeleteContentPolicy,
	contentDetectorManager detector.ContentDetectorManager,
	properties *finconfig.FineractProperties,
) *FileContentStoreService {
	return &FileContentStoreService{
		pathSanitizer:           pathSanitizer,
		pathRandomizer:          pathRandomizer,
		downloadContentPolicy:   downloadContentPolicy,
		preUploadContentPolicy:  preUploadContentPolicy,
		postUploadContentPolicy: postUploadContentPolicy,
		deleteContentPolicy:     deleteContentPolicy,
		contentDetectorManager:  contentDetectorManager,
		properties:              properties,
	}
}

var _ ContentStoreService = (*FileContentStoreService)(nil)

func (s *FileContentStoreService) Download(path string) (io.Reader, error) {
	if err := s.downloadContentPolicy.Check(&policy.ContentPolicyContext{Path: path}); err != nil {
		return nil, err
	}

	safePath := s.pathSanitizer.Sanitize(path)

	target, err := s.getPath(safePath, false)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(target)
	if err != nil {
		return nil, contentstoreexception.NewContentStoreException(err)
	}
	return f, nil
}

func (s *FileContentStoreService) Upload(path string, is io.Reader, mimeType string) (string, error) {
	if path == "" {
		return "", errors.New("Path missing")
	}
	if is == nil {
		return "", errors.New("Data missing")
	}

	if strings.TrimSpace(mimeType) == "" {
		detected, err := s.contentDetectorManager.Detect(&detector.ContentDetectorContext{FileName: path})
		if err == nil && detected != nil {
			mimeType = detected.MimeType
		}
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
	}

	if err := s.preUploadContentPolicy.Check(&policy.ContentPolicyContext{Path: path, MimeType: mimeType}); err != nil {
		return "", err
	}

	safePath := s.pathSanitizer.Sanitize(path)

	target, err := s.getPath(safePath, false)
	if err != nil {
		return "", err
	}
	if _, statErr := os.Stat(target); os.IsNotExist(statErr) {
		target, err = s.getPath(safePath, true)
		if err != nil {
			return "", err
		}
	}

	if err := writeToFile(target, is); err != nil {
		return "", contentstoreexception.NewContentStoreException(err)
	}

	relativePath := s.getRelativePath(target)

	in, err := os.Open(target)
	if err != nil {
		return "", contentstoreexception.NewContentStoreException(err)
	}
	defer in.Close()
	if err := s.postUploadContentPolicy.Check(&policy.ContentPolicyContext{
		Path:        path,
		InputStream: in,
		MimeType:    mimeType,
	}); err != nil {
		log.Printf("warn: Delete file because it didn't comply with the post-upload policy check: %s - %s", target, err.Error())
		_ = s.Delete(relativePath)
		return "", err
	}

	return relativePath, nil
}

func (s *FileContentStoreService) Delete(path string) error {
	if err := s.deleteContentPolicy.Check(&policy.ContentPolicyContext{Path: path}); err != nil {
		return err
	}

	safePath := s.pathSanitizer.Sanitize(path)

	target, err := s.getPath(safePath, false)
	if err != nil {
		return err
	}

	info, statErr := os.Stat(target)
	existed := statErr == nil && !info.IsDir()
	if statErr == nil {
		if err := os.Remove(target); err != nil {
			return contentstoreexception.NewContentStoreException(err)
		}
	}

	hasFiles, err := s.hasFiles(filepath.Dir(target))
	if err != nil {
		return contentstoreexception.NewContentStoreException(err)
	}
	if !hasFiles {
		_ = os.Remove(filepath.Dir(target))
	}

	if !existed {
		// no need to throw an Error, what's a caller going to do about it, so simply log a warning
		log.Printf("warn: Unable to delete file %s", safePath)
	}
	return nil
}

func (s *FileContentStoreService) GetType() contentstoredata.ContentStoreType {
	return contentstoredata.ContentStoreTypeFileSystem
}

func (s *FileContentStoreService) GetDelimiter() string {
	return Delimiter
}

func (s *FileContentStoreService) getPath(path string, randomize bool) (string, error) {
	if randomize {
		tail := filepath.Clean(path)
		file := filepath.Base(tail)
		parent := filepath.Dir(tail)
		p := filepath.Join(s.getRootPath(), parent, s.pathRandomizer.Randomize(), file)
		if _, err := os.Stat(filepath.Dir(p)); os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
				return "", contentstoreexception.NewContentStoreException(err)
			}
		}
		return p, nil
	}
	return filepath.Join(s.getRootPath(), path), nil
}

func (s *FileContentStoreService) getRelativePath(fullPath string) string {
	rel, err := filepath.Rel(s.getRootPath(), fullPath)
	if err != nil {
		return fullPath
	}
	return rel
}

func (s *FileContentStoreService) getRootPath() string {
	tenant := service.GetTenant()
	tenantName := ""
	if tenant != nil {
		tenantName = strings.ReplaceAll(tenant.Name, " ", "")
	}
	return filepath.Join(s.properties.Content.Filesystem.RootFolder, strings.TrimSpace(tenantName))
}

func (s *FileContentStoreService) hasFiles(folder string) (bool, error) {
	info, err := os.Stat(folder)
	if err != nil || !info.IsDir() {
		return false, nil
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			return true, nil
		}
	}
	return false, nil
}

func writeToFile(path string, is io.Reader) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, is)
	return err
}
