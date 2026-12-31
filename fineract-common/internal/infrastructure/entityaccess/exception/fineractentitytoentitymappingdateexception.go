package exception

import "fmt"

type FineractEntityToEntityMappingDateError struct {
	AbstractPlatformResourceNotFoundError
}

func NewFineractEntityToEntityMappingDateError(startDate, endDate string) *FineractEntityToEntityMappingDateError {
	return &FineractEntityToEntityMappingDateError{
		AbstractPlatformResourceNotFoundError: AbstractPlatformResourceNotFoundError{
			GlobalisationMessageCode: "error.msg.invalid.endDate",
			DefaultUserMessage:       fmt.Sprintf("EndDate %s cannot be before StartDate %s", endDate, startDate),
		},
	}
}
