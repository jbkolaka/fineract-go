package response

// StandingInstructionCreateResponse mirrors the Java DTO.
type StandingInstructionCreateResponse struct {
	ClientID   *int64 `json:"clientId,omitempty"`
	ResourceID *int64 `json:"resourceId,omitempty"`
}
