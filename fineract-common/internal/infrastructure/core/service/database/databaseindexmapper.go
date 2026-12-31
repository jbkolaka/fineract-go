package database

// DatabaseIndexMapper maps the index query resultset to IndexDetail objects.
//
// In Java this reads the SqlRowSet's first column (the index name) and builds
// IndexDetail instances. Go has no SqlRowSet — the Go equivalent iterates the
// rows from your query layer.
type DatabaseIndexMapper struct{}

// GetIndexDetails builds the IndexDetail list from the rowset.
func GetIndexDetails(rowset *SqlRowSet) []*IndexDetail {
	indexes := make([]*IndexDetail, 0)
	rowset.BeforeFirst()
	for rowset.Next() {
		indexes = append(indexes, NewIndexDetail(rowset.GetString(1)))
	}
	return indexes
}
