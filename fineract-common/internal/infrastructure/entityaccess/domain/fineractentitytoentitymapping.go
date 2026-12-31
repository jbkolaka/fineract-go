package domain

import (
	"fmt"
	"time"
)

type FineractEntityToEntityMappingDateError struct {
	StartDate string
	EndDate   string
}

func (e *FineractEntityToEntityMappingDateError) Error() string {
	return fmt.Sprintf("end date %s cannot be before start date %s", e.EndDate, e.StartDate)
}

type FineractEntityToEntityMapping struct {
	ID         int64                   `gorm:"primaryKey;autoIncrement"`
	RelationID *int64                  `gorm:"column:rel_id;uniqueIndex:idx_rel_from_to"`
	Relation   *FineractEntityRelation `gorm:"foreignKey:RelationID"`
	FromID     *int64                  `gorm:"column:from_id;uniqueIndex:idx_rel_from_to"`
	ToID       *int64                  `gorm:"column:to_id;uniqueIndex:idx_rel_from_to"`
	StartDate  *time.Time              `gorm:"column:start_date;type:date"`
	EndDate    *time.Time              `gorm:"column:end_date;type:date"`
}

func (FineractEntityToEntityMapping) TableName() string {
	return "m_entity_to_entity_mapping"
}

func NewFineractEntityToEntityMapping() *FineractEntityToEntityMapping {
	return &FineractEntityToEntityMapping{}
}

func NewMap(
	relation *FineractEntityRelation,
	fromID *int64,
	toID *int64,
	startDate *time.Time,
	endDate *time.Time,
) *FineractEntityToEntityMapping {
	var relID *int64
	if relation != nil {
		relID = &relation.ID
	}
	return &FineractEntityToEntityMapping{
		RelationID: relID,
		Relation:   relation,
		FromID:     fromID,
		ToID:       toID,
		StartDate:  startDate,
		EndDate:    endDate,
	}
}

func (m *FineractEntityToEntityMapping) UpdateFromID(fromID *int64) {
	m.FromID = fromID
}

func (m *FineractEntityToEntityMapping) UpdateToID(toID *int64) {
	m.ToID = toID
}

func (m *FineractEntityToEntityMapping) UpdatePeriod(startDate *time.Time, endDate *time.Time) error {
	if endDate != nil && startDate != nil && isDateBefore(*endDate, *startDate) {
		return &FineractEntityToEntityMappingDateError{
			StartDate: startDate.Format("2006-01-02"),
			EndDate:   endDate.Format("2006-01-02"),
		}
	}
	m.StartDate = startDate
	m.EndDate = endDate
	return nil
}

// isDateBefore mirrors Fineract's DateUtils.isBefore (comparing calendar dates only, ignoring time-of-day)
func isDateBefore(date1, date2 time.Time) bool {
	y1, m1, d1 := date1.Date()
	y2, m2, d2 := date2.Date()
	t1 := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	return t1.Before(t2)
}
