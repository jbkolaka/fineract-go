package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

const OfficeEntityAccessCacheName = "officeEntityAccess"

var officeRelationCodeNames = map[string]struct{}{
	"office_access_to_loan_products":    {},
	"office_access_to_savings_products": {},
	"office_access_to_fees/charges":     {},
}

type Office struct {
	ID        int64
	Hierarchy string
}

type AppUser interface {
	GetOffice() Office
}

type PlatformSecurityContext interface {
	AuthenticatedUser(ctx context.Context) (AppUser, error)
}

type OfficeRepository interface {
	FindIDsByHierarchyLike(ctx context.Context, hierarchyPattern string) ([]int64, error)
	FindIDsByHierarchyIn(ctx context.Context, hierarchies []string) ([]int64, error)
}

type OfficeRepositoryWrapper interface {
	FindOneWithNotFoundDetection(ctx context.Context, id int64) (Office, error)
}

type CacheStore interface {
	Get(key string) (any, bool)
	Set(key string, value any)
	EvictAll(cacheName string)
}

type TenantContextExtractor interface {
	GetTenantIdentifier(ctx context.Context) string
}

type FineractEntityAccessReadServiceImpl struct {
	context                                 PlatformSecurityContext
	db                                      *sql.DB
	fineractEntityRelationRepository        FineractEntityRelationRepositoryWrapper
	entityRelationRepository                FineractEntityRelationRepository
	fineractEntityToEntityMappingRepository FineractEntityToEntityMappingRepository
	officeRepository                        OfficeRepository
	officeRepositoryWrapper                 OfficeRepositoryWrapper
	cache                                   CacheStore
	tenantExtractor                         TenantContextExtractor
}

func NewFineractEntityAccessReadServiceImpl(
	context PlatformSecurityContext,
	db *sql.DB,
	fineractEntityRelationRepository FineractEntityRelationRepositoryWrapper,
	entityRelationRepository FineractEntityRelationRepository,
	fineractEntityToEntityMappingRepository FineractEntityToEntityMappingRepository,
	officeRepository OfficeRepository,
	officeRepositoryWrapper OfficeRepositoryWrapper,
	cache CacheStore,
	tenantExtractor TenantContextExtractor,
) *FineractEntityAccessReadServiceImpl {
	return &FineractEntityAccessReadServiceImpl{
		context:                                 context,
		db:                                      db,
		fineractEntityRelationRepository:        fineractEntityRelationRepository,
		entityRelationRepository:                entityRelationRepository,
		fineractEntityToEntityMappingRepository: fineractEntityToEntityMappingRepository,
		officeRepository:                        officeRepository,
		officeRepositoryWrapper:                 officeRepositoryWrapper,
		cache:                                   cache,
		tenantExtractor:                         tenantExtractor,
	}
}

const entityRelationSchema = "select id as id, code_name as mapping_Types from m_entity_relation "

func (s *FineractEntityAccessReadServiceImpl) RetrieveAllSupportedMappingTypes(ctx context.Context) ([]FineractEntityRelationData, error) {
	rows, err := s.db.QueryContext(ctx, entityRelationSchema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mapTypes []FineractEntityRelationData
	for rows.Next() {
		var mappingTypesID int64
		var mappingTypes sql.NullString
		if err := rows.Scan(&mappingTypesID, &mappingTypes); err != nil {
			return nil, err
		}
		var mtPtr *string
		if mappingTypes.Valid {
			mtPtr = &mappingTypes.String
		}
		mapTypes = append(mapTypes, *GetMappingTypes(&mappingTypesID, mtPtr))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return mapTypes, nil
}

const entityToEntitySchema = `
select eem.id as mapId,
eem.rel_id as relId,
eem.from_id as from_id,
eem.to_id as to_id,
eem.start_date as startDate,
eem.end_date as endDate,
case er.code_name
when 'office_access_to_loan_products' then o.name
when 'office_access_to_savings_products' then o.name
when 'office_access_to_fees/charges' then o.name
when 'role_access_to_loan_products' then r.name
when 'role_access_to_savings_products' then r.name
end as from_name,
case er.code_name
when 'office_access_to_loan_products' then lp.name
when 'office_access_to_savings_products' then sp.name
when 'office_access_to_fees/charges' then charge.name
when 'role_access_to_loan_products' then lp.name
when 'role_access_to_savings_products' then sp.name
end as to_name,
er.code_name
from m_entity_to_entity_mapping eem
join m_entity_relation er on eem.rel_id = er.id
left join m_office o on er.from_entity_type = 1 and eem.from_id = o.id
left join m_role r on er.from_entity_type = 5 and eem.from_id = r.id
left join m_product_loan lp on er.to_entity_type = 2 and eem.to_id = lp.id
left join m_savings_product sp on er.to_entity_type = 3 and eem.to_id = sp.id
left join m_charge charge on er.to_entity_type = 4 and eem.to_id = charge.id
where
er.id = ? and
( ? = 0 or from_id = ? ) and
( ? = 0 or to_id = ? ) `

func (s *FineractEntityAccessReadServiceImpl) RetrieveEntityToEntityMappings(
	ctx context.Context,
	mapID, fromID, toID int64,
) ([]FineractEntityToEntityMappingData, error) {
	rows, err := s.db.QueryContext(ctx, entityToEntitySchema, mapID, fromID, fromID, toID, toID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mapTypes []FineractEntityToEntityMappingData
	for rows.Next() {
		var rowMapID, rowRelID, rowFromID, rowToID int64
		var fromName, toName, codeName sql.NullString
		var startDate, endDate sql.NullTime

		if err := rows.Scan(
			&rowMapID,
			&rowRelID,
			&rowFromID,
			&rowToID,
			&startDate,
			&endDate,
			&fromName,
			&toName,
			&codeName,
		); err != nil {
			return nil, err
		}

		var fromEntity, toEntity *string
		if fromName.Valid {
			fromEntity = &fromName.String
		}
		if toName.Valid {
			toEntity = &toName.String
		}

		var startLocalDate, endLocalDate *LocalDateArray
		if startDate.Valid {
			startLocalDate = &LocalDateArray{Time: startDate.Time}
		}
		if endDate.Valid {
			endLocalDate = &LocalDateArray{Time: endDate.Time}
		}

		mapTypes = append(mapTypes, *GetRelatedEntitiesFull(
			&rowMapID,
			&rowRelID,
			&rowFromID,
			&rowToID,
			startLocalDate,
			endLocalDate,
			fromEntity,
			toEntity,
		))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	isOfficeRel, err := s.isOfficeRelation(ctx, mapID)
	if err != nil {
		return nil, err
	}
	if !isOfficeRel {
		return mapTypes, nil
	}

	user, err := s.context.AuthenticatedUser(ctx)
	if err != nil {
		return nil, err
	}

	officeIDs, err := s.officeRepository.FindIDsByHierarchyLike(ctx, user.GetOffice().Hierarchy+"%")
	if err != nil {
		return nil, err
	}

	visibleOfficeIDs := make(map[int64]struct{}, len(officeIDs))
	for _, id := range officeIDs {
		visibleOfficeIDs[id] = struct{}{}
	}

	var filtered []FineractEntityToEntityMappingData
	for _, mapping := range mapTypes {
		if mapping.FromID != nil {
			if _, ok := visibleOfficeIDs[*mapping.FromID]; ok {
				filtered = append(filtered, mapping)
			}
		}
	}
	return filtered, nil
}

func (s *FineractEntityAccessReadServiceImpl) isOfficeRelation(ctx context.Context, mapID int64) (bool, error) {
	relation, err := s.entityRelationRepository.FindByID(ctx, mapID)
	if err != nil || relation == nil {
		return false, err
	}
	_, ok := officeRelationCodeNames[relation.CodeName]
	return ok, nil
}

const retrieveOneMappingSQL = "select rel_id, from_id, to_id, start_date, end_date from m_entity_to_entity_mapping where id = ?"

func (s *FineractEntityAccessReadServiceImpl) RetrieveOneMapping(ctx context.Context, mapID int64) ([]FineractEntityToEntityMappingData, error) {
	rows, err := s.db.QueryContext(ctx, retrieveOneMappingSQL, mapID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []FineractEntityToEntityMappingData
	for rows.Next() {
		var relID, fromID, toID sql.NullInt64
		var startDate, endDate sql.NullTime

		if err := rows.Scan(&relID, &fromID, &toID, &startDate, &endDate); err != nil {
			return nil, err
		}

		var relIDPtr, fromIDPtr, toIDPtr *int64
		if relID.Valid {
			relIDPtr = &relID.Int64
		}
		if fromID.Valid {
			fromIDPtr = &fromID.Int64
		}
		if toID.Valid {
			toIDPtr = &toID.Int64
		}

		var startLocalDate, endLocalDate *LocalDateArray
		if startDate.Valid {
			startLocalDate = &LocalDateArray{Time: startDate.Time}
		}
		if endDate.Valid {
			endLocalDate = &LocalDateArray{Time: endDate.Time}
		}

		result = append(result, *GetRelatedEntities(relIDPtr, fromIDPtr, toIDPtr, startLocalDate, endLocalDate))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *FineractEntityAccessReadServiceImpl) RetrieveOfficeEntityAccess(
	ctx context.Context,
	accessType *FineractEntityAccessType,
	officeID int64,
	includeSubOffices bool,
) (FineractOfficeEntityAccessData, error) {
	var cacheKey string
	if s.cache != nil && s.tenantExtractor != nil {
		cacheKey = fmt.Sprintf("%s:%s%s_%d_%t",
			OfficeEntityAccessCacheName,
			s.tenantExtractor.GetTenantIdentifier(ctx),
			accessType.Str,
			officeID,
			includeSubOffices,
		)
		if cached, ok := s.cache.Get(cacheKey); ok {
			if typed, ok := cached.(FineractOfficeEntityAccessData); ok {
				return typed, nil
			}
		}
	}

	relation, err := s.fineractEntityRelationRepository.FindOneByCodeName(ctx, accessType.Str)
	if err != nil {
		return FineractOfficeEntityAccessData{}, err
	}

	office, err := s.officeRepositoryWrapper.FindOneWithNotFoundDetection(ctx, officeID)
	if err != nil {
		return FineractOfficeEntityAccessData{}, err
	}
	hierarchy := office.Hierarchy

	ancestorIDs, err := s.officeRepository.FindIDsByHierarchyIn(ctx, HierarchyWithAncestors(hierarchy))
	if err != nil {
		return FineractOfficeEntityAccessData{}, err
	}

	officeIDSet := make(map[int64]struct{}, len(ancestorIDs))
	for _, id := range ancestorIDs {
		officeIDSet[id] = struct{}{}
	}

	if includeSubOffices {
		subOfficeIDs, err := s.officeRepository.FindIDsByHierarchyLike(ctx, hierarchy+"%")
		if err != nil {
			return FineractOfficeEntityAccessData{}, err
		}
		for _, id := range subOfficeIDs {
			officeIDSet[id] = struct{}{}
		}
	}
	officeIDs := make([]int64, 0, len(officeIDSet))
	for id := range officeIDSet {
		officeIDs = append(officeIDs, id)
	}
	mappings, err := s.fineractEntityToEntityMappingRepository.FindByRelationID(ctx, relation)
	if err != nil {
		return FineractOfficeEntityAccessData{}, err
	}
	result := NewFineractOfficeEntityAccessDataFrom(mappings, officeIDs)
	if s.cache != nil && cacheKey != "" {
		s.cache.Set(cacheKey, result)
	}
	return result, nil
}
func HierarchyWithAncestors(hierarchy string) []string {
	seen := make(map[string]struct{})
	var hierarchies []string
	for i := strings.IndexByte(hierarchy, '.'); i >= 0; {
		prefix := hierarchy[:i+1]
		if _, exists := seen[prefix]; !exists {
			seen[prefix] = struct{}{}
			hierarchies = append(hierarchies, prefix)
		}
		next := strings.IndexByte(hierarchy[i+1:], '.')
		if next < 0 {
			break
		}
		i += 1 + next
	}
	return hierarchies
}
