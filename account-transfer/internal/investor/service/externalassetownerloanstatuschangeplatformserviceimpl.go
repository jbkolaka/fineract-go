package service

// ExternalAssetOwnerLoanStatusChangePlatformServiceImpl implements
// ExternalAssetOwnerLoanStatusChangePlatformService.
type ExternalAssetOwnerLoanStatusChangePlatformServiceImpl struct {
	businessEventNotifierService     eventservice.BusinessEventNotifierService
	configurationReadPlatformService configurationservice.ConfigurationReadPlatformService
	loanAccountOwnerTransferService  LoanAccountOwnerTransferService
}

const assetExternalizationOfNonActiveLoans = "asset-externalization-of-non-active-loans"

func NewExternalAssetOwnerLoanStatusChangePlatformServiceImpl(
	businessEventNotifierService eventservice.BusinessEventNotifierService,
	configurationReadPlatformService configurationservice.ConfigurationReadPlatformService,
	loanAccountOwnerTransferService LoanAccountOwnerTransferService,
) *ExternalAssetOwnerLoanStatusChangePlatformServiceImpl {
	return &ExternalAssetOwnerLoanStatusChangePlatformServiceImpl{
		businessEventNotifierService:     businessEventNotifierService,
		configurationReadPlatformService: configurationReadPlatformService,
		loanAccountOwnerTransferService:  loanAccountOwnerTransferService,
	}
}

// AddListeners registers the loan status changed listener. In Java this is
// annotated with @PostConstruct; in Go call it explicitly during startup.
func (s *ExternalAssetOwnerLoanStatusChangePlatformServiceImpl) AddListeners() {
	s.businessEventNotifierService.AddPostBusinessEventListener(
		loanevent.NewLoanStatusChangedBusinessEventType(),
		func(event *loanevent.LoanStatusChangedBusinessEvent) {
			loan := event.Loan()
			config, err := s.configurationReadPlatformService.RetrieveGlobalConfiguration(assetExternalizationOfNonActiveLoans)
			if err != nil {
				return
			}
			if config.IsEnabled() && event.OldStatus().IsActive() && (loan.IsClosed() || loan.Status().IsOverpaid()) {
				if err := s.loanAccountOwnerTransferService.HandleLoanClosedOrOverpaid(loan); err != nil {
					// log error; listener cannot return errors to the notifier
				}
			}
		},
	)
}
