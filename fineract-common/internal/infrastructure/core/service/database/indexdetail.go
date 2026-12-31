package database

// IndexDetail holds a database index name.
type IndexDetail struct {
	IndexName string
}

func NewIndexDetail(indexName string) *IndexDetail {
	return &IndexDetail{IndexName: indexName}
}

func (d *IndexDetail) GetIndexName() string {
	return d.IndexName
}
