package service

import (
	"errors"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jpa"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/attribute"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loanproductdomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanproduct/domain"
	loanproductexception "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanproduct/exception"
)

// ExternalAssetOwnerLoanProductAttributesReadServiceImpl implements
// ExternalAssetOwnerLoanProductAttributesReadService.
type ExternalAssetOwnerLoanProductAttributesReadServiceImpl struct {
	externalAssetOwnerLoanProductAttributesRepository investordomain.ExternalAssetOwnerLoanProductAttributesRepository
	loanProductRepository                             loanproductdomain.LoanProductRepository
	mapper                                            *ExternalAssetOwnerLoanProductAttributesMapper
	attributeProvider                                 *ExternalAssetOwnerLoanProductAttributeProvider
}

func NewExternalAssetOwnerLoanProductAttributesReadServiceImpl(
	externalAssetOwnerLoanProductAttributesRepository investordomain.ExternalAssetOwnerLoanProductAttributesRepository,
	loanProductRepository loanproductdomain.LoanProductRepository,
	mapper *ExternalAssetOwnerLoanProductAttributesMapper,
	attributeProvider *ExternalAssetOwnerLoanProductAttributeProvider,
) *ExternalAssetOwnerLoanProductAttributesReadServiceImpl {
	return &ExternalAssetOwnerLoanProductAttributesReadServiceImpl{
		externalAssetOwnerLoanProductAttributesRepository: externalAssetOwnerLoanProductAttributesRepository,
		loanProductRepository:                             loanProductRepository,
		mapper:                                            mapper,
		attributeProvider:                                 attributeProvider,
	}
}

var _ ExternalAssetOwnerLoanProductAttributesReadService = (*ExternalAssetOwnerLoanProductAttributesReadServiceImpl)(nil)

func (s *ExternalAssetOwnerLoanProductAttributesReadServiceImpl) RetrieveExternalAssetOwnerLoanProductAttributesTemplate() ([]*investordata.ExternalTransferLoanProductAttributesTemplateData, error) {
	var result []*investordata.ExternalTransferLoanProductAttributesTemplateData
	for _, attr := range s.attributeProvider.RetrieveAll() {
		s.addAttributeValues(&result, attr)
	}
	return result, nil
}

func (s *ExternalAssetOwnerLoanProductAttributesReadServiceImpl) RetrieveAllLoanProductAttributesByLoanProductID(loanProductID int64, attributeKey string) (*service.Page[*investordata.ExternalTransferLoanProductAttributesData], error) {
	if err := s.validateLoanProduct(loanProductID); err != nil {
		return nil, err
	}

	pageRequest := jpa.NewPageRequest(0, 100, jpa.SortBy("id"))

	pageOfAttributeData, err := s.externalAssetOwnerLoanProductAttributesRepository.FindAll(
		specificationForLoanProductIDAndAttributeKey(loanProductID, attributeKey), pageRequest)
	if err != nil {
		return nil, err
	}
	content := make([]*investordata.ExternalTransferLoanProductAttributesData, 0, len(pageOfAttributeData.Content))
	for _, a := range pageOfAttributeData.Content {
		content = append(content, s.mapper.MapLoanProductAttributes(a))
	}
	return &service.Page[*investordata.ExternalTransferLoanProductAttributesData]{
		Content:       content,
		TotalElements: int64(pageOfAttributeData.NumberOfElements),
	}, nil
}

func (s *ExternalAssetOwnerLoanProductAttributesReadServiceImpl) addAttributeValues(result *[]*investordata.ExternalTransferLoanProductAttributesTemplateData, attr attribute.ExternalAssetOwnerLoanProductAttribute) {
	for _, data := range *result {
		if data.AttributeKey == attr.AttributeKey() {
			return
		}
	}
	*result = append(*result, &investordata.ExternalTransferLoanProductAttributesTemplateData{
		AttributeKey:    attr.AttributeKey(),
		AttributeValues: attr.AttributeValues(),
		IsMultiValue:    attr.IsMultiValue(),
	})
}

func (s *ExternalAssetOwnerLoanProductAttributesReadServiceImpl) validateLoanProduct(loanProductID int64) error {
	if loanProductID == 0 {
		return errors.New("At least one of the following parameters must be provided: loanProductId")
	}
	exists, err := s.loanProductRepository.ExistsByID(loanProductID)
	if err != nil {
		return err
	}
	if !exists {
		return loanproductexception.NewLoanProductNotFoundException(loanProductID)
	}
	return nil
}

func specificationForLoanProductIDAndAttributeKey(loanProductID int64, attributeKey string) jpa.Specification {
	return func(root *jpa.Root, query *jpa.CriteriaQuery, cb *jpa.CriteriaBuilder) interface{} {
		var predicates []jpa.Predicate
		predicates = append(predicates, cb.Equal(root.Get("loanProductId"), loanProductID))
		if attributeKey != "" {
			predicates = append(predicates, cb.Equal(root.Get("attributeKey"), attributeKey))
		}
		return cb.And(predicates...)
	}
}
