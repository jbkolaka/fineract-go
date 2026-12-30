package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/group/data"
)

// TransferWritePlatformService defines write operations for client/group transfers.
type TransferWritePlatformService interface {
	TransferClientsBetweenGroups(request *groupdata.GroupTransferClientsRequest) (*groupdata.GroupCommandResponse, error)
	ProposeClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error)
	WithdrawClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error)
	AcceptClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error)
	RejectClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error)
	ProposeAndAcceptClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error)
}
