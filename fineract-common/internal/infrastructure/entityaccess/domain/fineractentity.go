package domain

type FineractEntity struct {
	EntityID *int64
	Type     *FineractEntityType
}

func NewFineractEntity() *FineractEntity {
	return &FineractEntity{}
}

func (e *FineractEntity) SetEntityID(entityID *int64) *FineractEntity {
	e.EntityID = entityID
	return e
}

func (e *FineractEntity) SetType(entityType *FineractEntityType) *FineractEntity {
	e.Type = entityType
	return e
}
