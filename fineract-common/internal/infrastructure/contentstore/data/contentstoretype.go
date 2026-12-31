package contentstoredata

// ContentStoreType represents the type of content store.
type ContentStoreType struct {
	value int
}

var (
	ContentStoreTypeFileSystem = ContentStoreType{value: 1}
	ContentStoreTypeS3         = ContentStoreType{value: 2}
)

var allContentStoreTypes = []ContentStoreType{
	ContentStoreTypeFileSystem,
	ContentStoreTypeS3,
}

func (t ContentStoreType) Value() int {
	return t.value
}

func (t ContentStoreType) Name() string {
	switch t {
	case ContentStoreTypeFileSystem:
		return "FILE_SYSTEM"
	case ContentStoreTypeS3:
		return "S3"
	default:
		return ""
	}
}

func (t ContentStoreType) String() string {
	return t.Name()
}

func ContentStoreTypeFromInt(value int) (ContentStoreType, bool) {
	for _, t := range allContentStoreTypes {
		if t.value == value {
			return t, true
		}
	}
	return ContentStoreType{}, false
}
