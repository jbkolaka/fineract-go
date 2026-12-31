package migration

import (
	"fmt"
)

type PreconditionFailedError struct {
	Message string
}

func (e *PreconditionFailedError) Error() string {
	return e.Message
}

type ValidationErrors struct {
	Errors []string
}

type Warnings struct {
	Messages []string
}

type Precondition interface {
	GetName() string
	GetSerializedObjectNamespace() string
	Warn(database any) Warnings
	Validate(database any) ValidationErrors
	Check(database any, changeLog *DatabaseChangeLog, changeSet *ChangeSet, listener any) error
}

type skippedChangeSetPrecondition struct{}

func newSkippedChangeSetPrecondition() Precondition {
	return &skippedChangeSetPrecondition{}
}

func (p *skippedChangeSetPrecondition) GetName() string {
	return "fineractSkippedChangeSet"
}

func (p *skippedChangeSetPrecondition) GetSerializedObjectNamespace() string {
	return "http://liquibase.org"
}

func (p *skippedChangeSetPrecondition) Warn(database any) Warnings {
	return Warnings{}
}

func (p *skippedChangeSetPrecondition) Validate(database any) ValidationErrors {
	return ValidationErrors{}
}

func (p *skippedChangeSetPrecondition) Check(database any, changeLog *DatabaseChangeLog, changeSet *ChangeSet, changeExecListener any) error {
	return &PreconditionFailedError{
		Message: fmt.Sprintf("Changeset %v is in %s", changeSet, PropertyNameSkipChangesets),
	}
}
