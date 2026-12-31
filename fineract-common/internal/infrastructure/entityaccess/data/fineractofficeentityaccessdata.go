package data

const AllEntitiesID int64 = 0

type FineractEntityToEntityMappingIdsView interface {
	GetFromID() *int64
	GetToID() *int64
}

type FineractOfficeEntityAccessData struct {
	AllEntitiesGranted  bool               `json:"allEntitiesGranted"`
	RestrictedEntityIDs map[int64]struct{} `json:"restrictedEntityIds"`
	GrantedEntityIDs    map[int64]struct{} `json:"grantedEntityIds"`
}

func NewFineractOfficeEntityAccessDataFrom(
	mappings []FineractEntityToEntityMappingIdsView,
	officeIDs []int64,
) FineractOfficeEntityAccessData {
	officeSet := make(map[int64]struct{}, len(officeIDs))
	for _, id := range officeIDs {
		officeSet[id] = struct{}{}
	}

	allEntitiesGranted := false
	restrictedEntityIDs := make(map[int64]struct{})
	grantedEntityIDs := make(map[int64]struct{})

	for _, mapping := range mappings {
		toID := mapping.GetToID()
		if toID == nil {
			continue
		}

		fromID := mapping.GetFromID()
		grantedToOffice := false
		if fromID != nil {
			if *fromID == AllEntitiesID {
				grantedToOffice = true
			} else if _, ok := officeSet[*fromID]; ok {
				grantedToOffice = true
			}
		}

		if *toID == AllEntitiesID {
			allEntitiesGranted = allEntitiesGranted || grantedToOffice
		} else {
			restrictedEntityIDs[*toID] = struct{}{}
			if grantedToOffice {
				grantedEntityIDs[*toID] = struct{}{}
			}
		}
	}

	return FineractOfficeEntityAccessData{
		AllEntitiesGranted:  allEntitiesGranted,
		RestrictedEntityIDs: restrictedEntityIDs,
		GrantedEntityIDs:    grantedEntityIDs,
	}
}

func (d FineractOfficeEntityAccessData) IsVisible(entityID int64) bool {
	if d.AllEntitiesGranted {
		return true
	}
	if _, restricted := d.RestrictedEntityIDs[entityID]; !restricted {
		return true
	}
	_, granted := d.GrantedEntityIDs[entityID]
	return granted
}
