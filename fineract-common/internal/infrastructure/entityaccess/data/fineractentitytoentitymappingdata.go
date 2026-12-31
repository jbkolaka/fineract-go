package data

import (
	"encoding/json"
	"time"
)

// LocalDateArray mirrors @JsonLocalDateArrayFormat, serializing time.Time as [YYYY, M, D]
type LocalDateArray struct {
	time.Time
}

func (d LocalDateArray) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal([]int{d.Year(), int(d.Month()), d.Day()})
}

func (d *LocalDateArray) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var parts []int
	if err := json.Unmarshal(data, &parts); err != nil {
		return err
	}
	if len(parts) == 3 {
		d.Time = time.Date(parts[0], time.Month(parts[1]), parts[2], 0, 0, 0, 0, time.UTC)
	}
	return nil
}

type FineractEntityToEntityMappingData struct {
	MapID      *int64          `json:"mapId,omitempty"`
	RelationID *int64          `json:"relationId,omitempty"`
	FromID     *int64          `json:"fromId,omitempty"`
	ToID       *int64          `json:"toId,omitempty"`
	StartDate  *LocalDateArray `json:"startDate,omitempty"`
	EndDate    *LocalDateArray `json:"endDate,omitempty"`
	FromEntity *string         `json:"fromEntity,omitempty"`
	ToEntity   *string         `json:"toEntity,omitempty"`
}

func NewFineractEntityToEntityMappingData() *FineractEntityToEntityMappingData {
	return &FineractEntityToEntityMappingData{}
}

func (d *FineractEntityToEntityMappingData) SetMapID(mapID *int64) *FineractEntityToEntityMappingData {
	d.MapID = mapID
	return d
}

func (d *FineractEntityToEntityMappingData) SetRelationID(relationID *int64) *FineractEntityToEntityMappingData {
	d.RelationID = relationID
	return d
}

func (d *FineractEntityToEntityMappingData) SetFromID(fromID *int64) *FineractEntityToEntityMappingData {
	d.FromID = fromID
	return d
}

func (d *FineractEntityToEntityMappingData) SetToID(toID *int64) *FineractEntityToEntityMappingData {
	d.ToID = toID
	return d
}

func (d *FineractEntityToEntityMappingData) SetStartDate(startDate *LocalDateArray) *FineractEntityToEntityMappingData {
	d.StartDate = startDate
	return d
}

func (d *FineractEntityToEntityMappingData) SetEndDate(endDate *LocalDateArray) *FineractEntityToEntityMappingData {
	d.EndDate = endDate
	return d
}

func (d *FineractEntityToEntityMappingData) SetFromEntity(fromEntity *string) *FineractEntityToEntityMappingData {
	d.FromEntity = fromEntity
	return d
}

func (d *FineractEntityToEntityMappingData) SetToEntity(toEntity *string) *FineractEntityToEntityMappingData {
	d.ToEntity = toEntity
	return d
}

func GetRelatedEntitiesFull(
	mapID *int64,
	relationID *int64,
	fromID *int64,
	toID *int64,
	startDate *LocalDateArray,
	endDate *LocalDateArray,
	fromEntity *string,
	toEntity *string,
) *FineractEntityToEntityMappingData {
	return NewFineractEntityToEntityMappingData().
		SetMapID(mapID).
		SetRelationID(relationID).
		SetFromID(fromID).
		SetToID(toID).
		SetStartDate(startDate).
		SetEndDate(endDate).
		SetFromEntity(fromEntity).
		SetToEntity(toEntity)
}

func GetRelatedEntities(
	relationID *int64,
	fromID *int64,
	toID *int64,
	startDate *LocalDateArray,
	endDate *LocalDateArray,
) *FineractEntityToEntityMappingData {
	return NewFineractEntityToEntityMappingData().
		SetMapID(nil).
		SetRelationID(relationID).
		SetFromID(fromID).
		SetToID(toID).
		SetStartDate(startDate).
		SetEndDate(endDate).
		SetFromEntity(nil).
		SetToEntity(nil)
}
