package domain

import (
	"strconv"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// ROOT_HIERARCHY mirrors Office.ROOT_HIERARCHY.
const ROOT_HIERARCHY = "."

// Office mirrors org.apache.fineract.organisation.office.domain.Office.
type Office struct {
	ID          int64
	ParentID    *int64
	Parent      *Office
	Children    []*Office
	Name        string
	Hierarchy   string
	OpeningDate time.Time
	ExternalID  core.ExternalId
	ParentName  string
}

func HeadOffice(name string, openingDate time.Time, externalID core.ExternalId) *Office {
	return newOffice(nil, name, openingDate, externalID)
}

func Create(parent *Office, name string, openingDate time.Time, externalID core.ExternalId) *Office {
	return newOffice(parent, name, openingDate, externalID)
}

func newOffice(parent *Office, name string, openingDate time.Time, externalID core.ExternalId) *Office {
	o := &Office{Parent: parent, OpeningDate: openingDate, Children: []*Office{}}
	if parent != nil {
		o.ParentID = &parent.ID
		parent.AddChild(o)
	}
	o.Name = trimToNull(name)
	o.ExternalID = externalID
	return o
}

func trimToNull(s string) string {
	return strings.TrimSpace(s)
}

func intToString(v int64) string {
	return strconv.FormatInt(v, 10)
}

func sameDate(a, b time.Time) bool {
	return core.SameDate(&a, &b)
}

func (o *Office) AddChild(child *Office) {
	o.Children = append(o.Children, child)
}

// Update mirrors Office.update(newName, newOpeningDate, newExternalId).
func (o *Office) Update(newName string, newOpeningDate *time.Time, newExternalID core.ExternalId) map[string]any {
	changes := map[string]any{}
	if newOpeningDate != nil && !sameDate(*newOpeningDate, o.OpeningDate) {
		changes["openingDate"] = *newOpeningDate
		o.OpeningDate = *newOpeningDate
	}
	if newName != "" && newName != o.Name {
		changes["name"] = newName
		o.Name = newName
	}
	currentExternalID := o.ExternalID.GetValue()
	if !newExternalID.IsEmpty() && newExternalID.GetValue() != currentExternalID {
		changes["externalId"] = newExternalID.GetValue()
		o.ExternalID = newExternalID
	}
	return changes
}

// UpdateParent mirrors Office.update(Office newParent).
func (o *Office) UpdateParent(newParent *Office) error {
	if o.Parent == nil {
		return &RootOfficeParentCannotBeUpdated{}
	}
	if newParent != nil && o.IdentifiedBy(newParent.ID) {
		return &CannotUpdateOfficeWithParentOfficeSameAsSelf{OfficeID: o.ID, ParentID: newParent.ID}
	}
	o.Parent = newParent
	if newParent != nil {
		o.ParentID = &newParent.ID
	} else {
		o.ParentID = nil
	}
	o.GenerateHierarchy()
	return nil
}

func (o *Office) IdentifiedBy(id int64) bool {
	return o.ID == id
}

func (o *Office) GenerateHierarchy() {
	if o.Parent != nil {
		o.Hierarchy = o.Parent.HierarchyOf(o.ID)
	} else {
		o.Hierarchy = ROOT_HIERARCHY
	}
	for _, child := range o.Children {
		child.GenerateHierarchy()
	}
}

func (o *Office) HierarchyOf(id int64) string {
	return o.Hierarchy + intToString(id) + "."
}

func (o *Office) HasParentOf(other *Office) bool {
	return o.Parent != nil && other != nil && o.Parent.ID == other.ID
}

func (o *Office) DoesNotHaveAnOfficeInHierarchyWithID(id int64) bool {
	return !o.HasAnOfficeInHierarchyWithID(id)
}

func (o *Office) HasAnOfficeInHierarchyWithID(id int64) bool {
	if o.IdentifiedBy(id) {
		return true
	}
	for _, child := range o.Children {
		if child.HasAnOfficeInHierarchyWithID(id) {
			return true
		}
	}
	return false
}

func (o *Office) IsOpeningDateBefore(baseDate *time.Time) bool {
	return core.IsBefore(&o.OpeningDate, baseDate)
}

func (o *Office) IsOpeningDateAfter(baseDate *time.Time) bool {
	return core.IsAfter(&o.OpeningDate, baseDate)
}

func (o *Office) GetOpeningLocalDate() time.Time {
	return o.OpeningDate
}

// Exceptions translated from org.apache.fineract.organisation.office.exception.

type OfficeNotFoundException struct {
	ID         *int64
	ExternalID *core.ExternalId
}

func (e *OfficeNotFoundException) Error() string {
	if e.ExternalID != nil {
		return "Office with external identifier " + e.ExternalID.String() + " does not exist"
	}
	if e.ID != nil {
		return "Office with identifier " + intToString(*e.ID) + " does not exist"
	}
	return "Office does not exist"
}

func (e *OfficeNotFoundException) Status() int { return 404 }
func (e *OfficeNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	if e.ExternalID != nil {
		return core.NewGlobalErrorResponse(404, "error.msg.office.external.id.invalid", e.Error(), e.Error(),
			[]core.ApiParameterError{core.GeneralError("error.msg.office.external.id.invalid", e.Error(), e.ExternalID.String())})
	}
	var args []any
	if e.ID != nil {
		args = append(args, *e.ID)
	}
	return core.NewGlobalErrorResponse(404, "error.msg.office.id.invalid", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.office.id.invalid", e.Error(), args...)})
}

type RootOfficeParentCannotBeUpdated struct{}

func (e *RootOfficeParentCannotBeUpdated) Error() string {
	return "The root office must not be set with a parent office."
}
func (e *RootOfficeParentCannotBeUpdated) Status() int { return 403 }
func (e *RootOfficeParentCannotBeUpdated) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(403, "error.msg.office.cannot.update.parent.office.of.root.office",
		e.Error(), e.Error(), []core.ApiParameterError{core.GeneralError("error.msg.office.cannot.update.parent.office.of.root.office", e.Error())})
}

type CannotUpdateOfficeWithParentOfficeSameAsSelf struct {
	OfficeID int64
	ParentID int64
}

func (e *CannotUpdateOfficeWithParentOfficeSameAsSelf) Error() string {
	return "Cannot update office with parent same as self."
}
func (e *CannotUpdateOfficeWithParentOfficeSameAsSelf) Status() int { return 403 }
func (e *CannotUpdateOfficeWithParentOfficeSameAsSelf) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(403, "error.msg.office.parentId.same.as.id", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.office.parentId.same.as.id", e.Error(), e.OfficeID, e.ParentID)})
}
