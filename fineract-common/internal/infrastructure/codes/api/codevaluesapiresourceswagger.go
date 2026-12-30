package api

// CodeValuesApiResourceSwagger holds the request/response schema definitions
// used for OpenAPI documentation.
type CodeValuesApiResourceSwagger struct{}

// GetCodeValuesDataResponse is the response for a code value.
type GetCodeValuesDataResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	Active      *bool  `json:"active"`
	Mandatory   *bool  `json:"mandatory"`
}

// PostCodeValuesDataRequest is the request for creating a code value.
type PostCodeValuesDataRequest struct {
	Name        string `json:"name"`
	IsActive    *bool  `json:"isActive"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

// PostCodeValueDataResponse is the response for creating a code value.
type PostCodeValueDataResponse struct {
	ResourceID    int64 `json:"resourceId"`
	SubResourceID int64 `json:"subResourceId"`
}

// PutCodeValuesDataRequest is the request for updating a code value.
type PutCodeValuesDataRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	IsActive    *bool  `json:"isActive"`
}

// PutCodeValueDataResponse is the response for updating a code value.
type PutCodeValueDataResponse struct {
	ResourceID int64                       `json:"resourceId"`
	Changes    *PutCodeValueChangesSwagger `json:"changes"`
}

// PutCodeValueChangesSwagger holds the changes of an update.
type PutCodeValueChangesSwagger struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

// DeleteCodeValueDataResponse is the response for deleting a code value.
type DeleteCodeValueDataResponse struct {
	ResourceID    int64 `json:"resourceId"`
	SubResourceID int64 `json:"subResourceId"`
}
