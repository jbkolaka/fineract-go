package api

// CodesApiResourceSwagger holds the request/response schema definitions used
// for OpenAPI documentation.
type CodesApiResourceSwagger struct{}

// GetCodesResponse is the response for a code.
type GetCodesResponse struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	SystemDefined bool   `json:"systemDefined"`
}

// PostCodesRequest is the request for creating a code.
type PostCodesRequest struct {
	Name string `json:"name"`
}

// PostCodesResponse is the response for creating a code.
type PostCodesResponse struct {
	ResourceID int64 `json:"resourceId"`
}

// PutCodesRequest is the request for updating a code.
type PutCodesRequest struct {
	Name string `json:"name"`
}

// PutCodesResponse is the response for updating a code.
type PutCodesResponse struct {
	ResourceID int64                      `json:"resourceId"`
	Changes    *PutCodesAPIChangesSwagger `json:"changes"`
}

// PutCodesAPIChangesSwagger holds the changes of an update.
type PutCodesAPIChangesSwagger struct {
	Name string `json:"name"`
}

// DeleteCodesResponse is the response for deleting a code.
type DeleteCodesResponse struct {
	ResourceID int64 `json:"resourceId"`
}
