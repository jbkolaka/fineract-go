package data

type FineractEntityRelationData struct {
	ID             *int64  `json:"id,omitempty"`
	FromEntityType *int    `json:"fromEntityType,omitempty"`
	ToEntityType   *int    `json:"toEntityType,omitempty"`
	MappingTypes   *string `json:"mappingTypes,omitempty"`
}

func NewFineractEntityRelationData() *FineractEntityRelationData {
	return &FineractEntityRelationData{}
}

func (d *FineractEntityRelationData) SetID(id *int64) *FineractEntityRelationData {
	d.ID = id
	return d
}

func (d *FineractEntityRelationData) SetFromEntityType(fromEntityType *int) *FineractEntityRelationData {
	d.FromEntityType = fromEntityType
	return d
}

func (d *FineractEntityRelationData) SetToEntityType(toEntityType *int) *FineractEntityRelationData {
	d.ToEntityType = toEntityType
	return d
}

func (d *FineractEntityRelationData) SetMappingTypes(mappingTypes *string) *FineractEntityRelationData {
	d.MappingTypes = mappingTypes
	return d
}

func GetMappingTypes(id *int64, mappingTypes *string) *FineractEntityRelationData {
	var fromEntityType *int = nil
	var toEntityType *int = nil
	return NewFineractEntityRelationData().
		SetID(id).
		SetFromEntityType(fromEntityType).
		SetToEntityType(toEntityType).
		SetMappingTypes(mappingTypes)
}
