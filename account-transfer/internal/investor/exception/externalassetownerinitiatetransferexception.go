package exception

// ExternalAssetOwnerInitiateTransferException is thrown when an external asset
// owner transfer cannot be initiated.
type ExternalAssetOwnerInitiateTransferException struct {
	message string
}

func NewExternalAssetOwnerInitiateTransferException(message string) *ExternalAssetOwnerInitiateTransferException {
	return &ExternalAssetOwnerInitiateTransferException{message: message}
}

func (e *ExternalAssetOwnerInitiateTransferException) Error() string {
	return e.message
}
