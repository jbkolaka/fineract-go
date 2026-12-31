package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

const (
	fromEntityTypeParam = "fromId"
	toEntityTypeParam   = "toId"
	startDateParam      = "startDate"
	endDateParam        = "endDate"
)

type JsonCommand interface {
	CommandID() int64
	Json() string
	LongValueOfParameterNamed(parameterName string) (*int64, error)
	StringValueOfParameterNamed(parameterName string) (*string, error)
	LocalDateValueOfParameterNamed(parameterName string) (*time.Time, error)
	IsChangeInLongParameterNamed(parameterName string, existingValue *int64) bool
	IsChangeInDateParameterNamed(parameterName string, existingValue *time.Time) bool
}

type CommandProcessingResult struct {
	EntityID  *int64
	CommandID *int64
}

type PlatformDataIntegrityError struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
}

func (e *PlatformDataIntegrityError) Error() string {
	return e.DefaultUserMessage
}

type FineractEntityAccessWriteServiceImpl struct {
	fineractEntityRelationRepositoryWrapper        FineractEntityRelationRepositoryWrapper
	fineractEntityToEntityMappingRepository        FineractEntityToEntityMappingRepository
	fineractEntityToEntityMappingRepositoryWrapper FineractEntityToEntityMappingRepositoryWrapper
	fromApiJsonDeserializer                        FineractEntityDataValidator
	cache                                          CacheStore
}

func NewFineractEntityAccessWriteServiceImpl(
	fineractEntityRelationRepositoryWrapper FineractEntityRelationRepositoryWrapper,
	fineractEntityToEntityMappingRepository FineractEntityToEntityMappingRepository,
	fineractEntityToEntityMappingRepositoryWrapper FineractEntityToEntityMappingRepositoryWrapper,
	fromApiJsonDeserializer FineractEntityDataValidator,
	cache CacheStore,
) *FineractEntityAccessWriteServiceImpl {
	return &FineractEntityAccessWriteServiceImpl{
		fineractEntityRelationRepositoryWrapper:        fineractEntityRelationRepositoryWrapper,
		fineractEntityToEntityMappingRepository:        fineractEntityToEntityMappingRepository,
		fineractEntityToEntityMappingRepositoryWrapper: fineractEntityToEntityMappingRepositoryWrapper,
		fromApiJsonDeserializer:                        fromApiJsonDeserializer,
		cache:                                          cache,
	}
}

func (s *FineractEntityAccessWriteServiceImpl) CreateEntityToEntityMapping(
	ctx context.Context,
	relID int64,
	command JsonCommand,
) (CommandProcessingResult, error) {
	if s.cache != nil {
		defer s.cache.EvictAll(OfficeEntityAccessCacheName)
	}

	if err := s.fromApiJsonDeserializer.ValidateForCreate(command.Json()); err != nil {
		return CommandProcessingResult{}, err
	}

	mapID, err := s.fineractEntityRelationRepositoryWrapper.FindOneWithNotFoundDetection(ctx, relID)
	if err != nil {
		return CommandProcessingResult{}, err
	}

	fromID, err := command.LongValueOfParameterNamed(fromEntityTypeParam)
	if err != nil {
		return CommandProcessingResult{}, err
	}
	toID, err := command.LongValueOfParameterNamed(toEntityTypeParam)
	if err != nil {
		return CommandProcessingResult{}, err
	}
	startDate, err := command.LocalDateValueOfParameterNamed(startDateParam)
	if err != nil {
		return CommandProcessingResult{}, err
	}
	endDate, err := command.LocalDateValueOfParameterNamed(endDateParam)
	if err != nil {
		return CommandProcessingResult{}, err
	}

	if fromID != nil && toID != nil {
		if err := s.fromApiJsonDeserializer.CheckForEntity(ctx, fmt.Sprintf("%d", relID), *fromID, *toID); err != nil {
			return CommandProcessingResult{}, err
		}
	}

	if endDate != nil && startDate != nil && isDateBefore(*endDate, *startDate) {
		return CommandProcessingResult{}, NewFineractEntityToEntityMappingDateError(
			startDate.Format("2006-01-02"),
			endDate.Format("2006-01-02"),
		)
	}

	newMap := NewMap(mapID, fromID, toID, startDate, endDate)

	if err := s.fineractEntityToEntityMappingRepository.Save(ctx, newMap); err != nil {
		return CommandProcessingResult{}, s.handleDataIntegrityIssues(command, err)
	}

	cmdID := command.CommandID()
	return CommandProcessingResult{
		EntityID:  &newMap.ID,
		CommandID: &cmdID,
	}, nil
}

func (s *FineractEntityAccessWriteServiceImpl) UpdateEntityToEntityMapping(
	ctx context.Context,
	mapID int64,
	command JsonCommand,
) (CommandProcessingResult, error) {
	if s.cache != nil {
		defer s.cache.EvictAll(OfficeEntityAccessCacheName)
	}

	if err := s.fromApiJsonDeserializer.ValidateForUpdate(command.Json()); err != nil {
		return CommandProcessingResult{}, err
	}

	mapForUpdate, err := s.fineractEntityToEntityMappingRepositoryWrapper.FindOneWithNotFoundDetection(ctx, mapID)
	if err != nil {
		return CommandProcessingResult{}, err
	}

	relID := fmt.Sprintf("%d", mapForUpdate.Relation.ID)
	fromID, err := command.LongValueOfParameterNamed(fromEntityTypeParam)
	if err != nil {
		return CommandProcessingResult{}, err
	}
	toID, err := command.LongValueOfParameterNamed(toEntityTypeParam)
	if err != nil {
		return CommandProcessingResult{}, err
	}

	if fromID != nil && toID != nil {
		if err := s.fromApiJsonDeserializer.CheckForEntity(ctx, relID, *fromID, *toID); err != nil {
			return CommandProcessingResult{}, err
		}
	}

	changes, err := applyChanges(mapForUpdate, command)
	if err != nil {
		return CommandProcessingResult{}, err
	}

	if len(changes) > 0 {
		if err := s.fineractEntityToEntityMappingRepository.Save(ctx, mapForUpdate); err != nil {
			return CommandProcessingResult{}, s.handleDataIntegrityIssues(command, err)
		}
	}

	cmdID := command.CommandID()
	return CommandProcessingResult{
		EntityID:  &mapForUpdate.ID,
		CommandID: &cmdID,
	}, nil
}

func (s *FineractEntityAccessWriteServiceImpl) DeleteEntityToEntityMapping(
	ctx context.Context,
	mapID int64,
) (CommandProcessingResult, error) {
	if s.cache != nil {
		defer s.cache.EvictAll(OfficeEntityAccessCacheName)
	}

	deleteMap, err := s.fineractEntityToEntityMappingRepositoryWrapper.FindOneWithNotFoundDetection(ctx, mapID)
	if err != nil {
		return CommandProcessingResult{}, err
	}

	if err := s.fineractEntityToEntityMappingRepository.Delete(ctx, deleteMap); err != nil {
		return CommandProcessingResult{}, err
	}

	return CommandProcessingResult{
		EntityID: &deleteMap.ID,
	}, nil
}

func applyChanges(mapping *FineractEntityToEntityMapping, command JsonCommand) (map[string]any, error) {
	actualChanges := make(map[string]any, 9)

	if command.IsChangeInLongParameterNamed(fromEntityTypeParam, mapping.FromID) {
		newValue, err := command.LongValueOfParameterNamed(fromEntityTypeParam)
		if err != nil {
			return nil, err
		}
		actualChanges[fromEntityTypeParam] = newValue
		mapping.UpdateFromID(newValue)
	}

	if command.IsChangeInLongParameterNamed(toEntityTypeParam, mapping.ToID) {
		newValue, err := command.LongValueOfParameterNamed(toEntityTypeParam)
		if err != nil {
			return nil, err
		}
		actualChanges[toEntityTypeParam] = newValue
		mapping.UpdateToID(newValue)
	}

	startDate := mapping.StartDate
	if command.IsChangeInDateParameterNamed(startDateParam, startDate) {
		valueAsInput, err := command.StringValueOfParameterNamed(startDateParam)
		if err != nil {
			return nil, err
		}
		actualChanges[startDateParam] = valueAsInput
		startDate, err = command.LocalDateValueOfParameterNamed(startDateParam)
		if err != nil {
			return nil, err
		}
	}

	endDate := mapping.EndDate
	if command.IsChangeInDateParameterNamed(endDateParam, endDate) {
		valueAsInput, err := command.StringValueOfParameterNamed(endDateParam)
		if err != nil {
			return nil, err
		}
		actualChanges[endDateParam] = valueAsInput
		endDate, err = command.LocalDateValueOfParameterNamed(endDateParam)
		if err != nil {
			return nil, err
		}
	}

	if err := mapping.UpdatePeriod(startDate, endDate); err != nil {
		return nil, err
	}

	return actualChanges, nil
}

func (s *FineractEntityAccessWriteServiceImpl) handleDataIntegrityIssues(command JsonCommand, err error) error {
	slog.Error("Problem occurred in handleDataIntegrityIssues function", "error", err)
	if strings.Contains(err.Error(), "rel_id_from_id_to_id") {
		fromID, _ := command.StringValueOfParameterNamed(fromEntityTypeParam)
		toID, _ := command.StringValueOfParameterNamed(toEntityTypeParam)
		var fromStr, toStr string
		if fromID != nil {
			fromStr = *fromID
		}
		if toID != nil {
			toStr = *toID
		}
		return &PlatformDataIntegrityError{
			GlobalisationMessageCode: "error.msg.duplicate.entity.mapping",
			DefaultUserMessage:       fmt.Sprintf("EntityMapping from %s to %s already exist", fromStr, toStr),
		}
	}

	slog.Error("Error occurred.", "error", err)
	return &PlatformDataIntegrityError{
		GlobalisationMessageCode: "error.msg.entity.mapping",
		DefaultUserMessage:       "Unknown data integrity issue with resource.",
	}
}
