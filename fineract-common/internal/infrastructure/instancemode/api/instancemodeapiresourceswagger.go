package api

import "fmt"

type ChangeInstanceModeRequest struct {
	ReadEnabled         bool `json:"readEnabled"`
	WriteEnabled        bool `json:"writeEnabled"`
	BatchWorkerEnabled  bool `json:"batchWorkerEnabled"`
	BatchManagerEnabled bool `json:"batchManagerEnabled"`
}

func (r ChangeInstanceModeRequest) String() string {
	return fmt.Sprintf(
		"ChangeInstanceModeRequest(readEnabled=%t, writeEnabled=%t, batchWorkerEnabled=%t, batchManagerEnabled=%t)",
		r.ReadEnabled,
		r.WriteEnabled,
		r.BatchWorkerEnabled,
		r.BatchManagerEnabled,
	)
}
