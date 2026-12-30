package search

import (
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jpa"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service/search/domain"
)

// SearchingExternalAssetOwnerRepositoryImpl implements
// SearchingExternalAssetOwnerRepository using a JPA Criteria-like query.
//
// In Java this uses JPA's EntityManager/CriteriaBuilder/CriteriaQuery and a
// Spring Data Specification. Go has no JPA equivalent, so this is a sketch:
// the CriteriaBuilder/CriteriaQuery/Root/Path/Predicate/Order/TypedQuery types
// are assumed to exist in a `jpa` package that wraps your query layer (e.g.
// GORM, squirrel, or raw SQL builders). The query construction logic below
// mirrors the Java flow: build predicates, apply the specification, add ordering,
// select the projection, execute, and read a page.
type SearchingExternalAssetOwnerRepositoryImpl struct {
	entityManager        jpa.EntityManager
	criteriaQueryFactory jpa.CriteriaQueryFactory
}

func NewSearchingExternalAssetOwnerRepositoryImpl(
	entityManager jpa.EntityManager,
	criteriaQueryFactory jpa.CriteriaQueryFactory,
) *SearchingExternalAssetOwnerRepositoryImpl {
	return &SearchingExternalAssetOwnerRepositoryImpl{
		entityManager:        entityManager,
		criteriaQueryFactory: criteriaQueryFactory,
	}
}

var _ SearchingExternalAssetOwnerRepository = (*SearchingExternalAssetOwnerRepositoryImpl)(nil)

func (r *SearchingExternalAssetOwnerRepositoryImpl) SearchInvestorData(
	searchRequest service.PagedRequest[searchdomain.ExternalAssetOwnerSearchRequest],
) (*service.Page[*SearchedExternalAssetOwner], error) {
	request := searchRequest.Request()
	if request == nil {
		return nil, jpa.ErrMissingRequest // adjust to your error type
	}
	pageable := searchRequest.ToPageable()

	cb := r.entityManager.GetCriteriaBuilder()
	query := cb.CreateQuery(SearchedExternalAssetOwner{})
	root := query.From(domain.ExternalAssetOwnerTransfer{})
	details := root.Join("externalAssetOwnerTransferDetails", jpa.JoinTypeLeft)
	owner := root.Get("owner")

	spec := func(root *jpa.Root, query *jpa.CriteriaQuery, builder *jpa.CriteriaBuilder) interface{} {
		o := root.Get("owner")
		var predicates []jpa.Predicate

		if strings.TrimSpace(request.Text()) != "" {
			searchLikeValue := "%" + request.Text() + "%"
			predicates = append(predicates, builder.Or(
				builder.Like(root.Get("externalId"), searchLikeValue),
				builder.Like(o.Get("externalId"), searchLikeValue),
				builder.Like(root.Get("externalLoanId"), searchLikeValue),
			))
		}

		if request.SubmittedFromDate() != nil {
			predicates = append(predicates, builder.GreaterThanOrEqualTo(root.Get("settlementDate"), request.SubmittedFromDate()))
		}
		if request.SubmittedToDate() != nil {
			predicates = append(predicates, builder.LessThanOrEqualTo(root.Get("settlementDate"), request.SubmittedToDate()))
		}

		if request.EffectiveFromDate() != nil {
			predicates = append(predicates, builder.GreaterThanOrEqualTo(root.Get("effectiveDateFrom"), request.EffectiveFromDate()))
		}
		if request.EffectiveToDate() != nil {
			predicates = append(predicates, builder.LessThanOrEqualTo(root.Get("effectiveDateTo"), request.EffectiveToDate()))
		}

		return builder.And(predicates...)
	}
	r.criteriaQueryFactory.ApplySpecificationToCriteria(root, spec, query)

	orders := r.criteriaQueryFactory.OrdersFromPageable(pageable, cb, root, func() jpa.Order {
		return cb.Desc(root.Get("settlementDate"))
	})
	query.OrderBy(orders)

	query.Select(cb.Construct(SearchedExternalAssetOwner{},
		root.Get("id"), root.Get("loanId"), root.Get("externalLoanId"),
		owner.Get("externalId"), root.Get("externalId"), root.Get("externalGroupId"), root.Get("status"), root.Get("subStatus"),
		root.Get("purchasePriceRatio"), root.Get("settlementDate"), root.Get("effectiveDateFrom"), root.Get("effectiveDateTo"),
		details.Get("id"), details.Get("totalOutstanding"), details.Get("totalPrincipalOutstanding"),
		details.Get("totalInterestOutstanding"), details.Get("totalFeeChargesOutstanding"),
		details.Get("totalPenaltyChargesOutstanding"), details.Get("totalOverpaid"),
	))

	queryToExecute := r.entityManager.CreateQuery(query)
	return r.criteriaQueryFactory.ReadPage(queryToExecute, domain.ExternalAssetOwnerTransfer{}, pageable, spec)
}
