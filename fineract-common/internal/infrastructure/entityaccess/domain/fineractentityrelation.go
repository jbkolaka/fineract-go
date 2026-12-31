package domain

type FineractEntityRelation struct {
	ID                            int64                            `gorm:"primaryKey;autoIncrement"`
	FineractEntityToEntityMapping []*FineractEntityToEntityMapping `gorm:"foreignKey:RelationID;constraint:OnDelete:CASCADE"`
	FromEntityType                string                           `gorm:"column:from_entity_type;size:10;not null"`
	ToEntityType                  string                           `gorm:"column:to_entity_type;size:10;not null"`
	CodeName                      string                           `gorm:"column:code_name;size:50;not null"`
}

func (FineractEntityRelation) TableName() string {
	return "m_entity_relation"
}

func NewFineractEntityRelation() *FineractEntityRelation {
	return &FineractEntityRelation{
		FineractEntityToEntityMapping: make([]*FineractEntityToEntityMapping, 0),
	}
}

func (r *FineractEntityRelation) GetFineractEntityToEntityMapping() []*FineractEntityToEntityMapping {
	return r.FineractEntityToEntityMapping
}

func (r *FineractEntityRelation) SetFineractEntityToEntityMapping(mapping []*FineractEntityToEntityMapping) *FineractEntityRelation {
	r.FineractEntityToEntityMapping = mapping
	return r
}

func (r *FineractEntityRelation) SetFromEntityType(fromEntityType string) *FineractEntityRelation {
	r.FromEntityType = fromEntityType
	return r
}

func (r *FineractEntityRelation) SetToEntityType(toEntityType string) *FineractEntityRelation {
	r.ToEntityType = toEntityType
	return r
}

func (r *FineractEntityRelation) SetCodeName(codeName string) *FineractEntityRelation {
	r.CodeName = codeName
	return r
}
