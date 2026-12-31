package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	businessdateData "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/mapper"
)

type memoryBusinessDateRepository struct {
	values           map[domain.BusinessDateType]domain.BusinessDate
	failSaveFor      domain.BusinessDateType
	nextID           int64
}

func newMemoryBusinessDateRepository() *memoryBusinessDateRepository {
	return &memoryBusinessDateRepository{values: make(map[domain.BusinessDateType]domain.BusinessDate)}
}

func (r *memoryBusinessDateRepository) WithinTransaction(ctx context.Context, operation func(context.Context) error) error {
	before := make(map[domain.BusinessDateType]domain.BusinessDate, len(r.values))
	for key, value := range r.values {
		before[key] = value
	}
	if err := operation(ctx); err != nil {
		r.values = before
		return err
	}
	return nil
}

func (r *memoryBusinessDateRepository) FindByType(_ context.Context, dateType domain.BusinessDateType) (*domain.BusinessDate, error) {
	value, ok := r.values[dateType]
	if !ok {
		return nil, domain.ErrBusinessDateNotFound
	}
	return &value, nil
}

func (r *memoryBusinessDateRepository) FindAllBusinessDates(context.Context) ([]domain.BusinessDate, error) {
	result := make([]domain.BusinessDate, 0, len(r.values))
	for _, value := range r.values {
		result = append(result, value)
	}
	return result, nil
}

func (r *memoryBusinessDateRepository) Save(_ context.Context, value *domain.BusinessDate) (*domain.BusinessDate, error) {
	if value.Type == r.failSaveFor {
		return nil, errors.New("injected save failure")
	}
	if value.ID == 0 {
		r.nextID++
		value.ID = r.nextID
	}
	value.Version++
	r.values[value.Type] = *value
	copy := *value
	return &copy, nil
}

type staticBusinessDateConfiguration struct {
	enabled       bool
	adjustCOBDate bool
}

func (c staticBusinessDateConfiguration) IsBusinessDateEnabled(context.Context) (bool, error) {
	return c.enabled, nil
}
func (c staticBusinessDateConfiguration) IsCOBDateAdjustmentEnabled(context.Context) (bool, error) {
	return c.adjustCOBDate, nil
}

func TestUpdateBusinessDateAndAdjustCOBDateAtomically(t *testing.T) {
	ctx := context.Background()
	repository := newMemoryBusinessDateRepository()
	repository.failSaveFor = domain.BusinessDateTypeCOBDate
	configuration := staticBusinessDateConfiguration{enabled: true, adjustCOBDate: true}
	writeService, err := NewBusinessDateWritePlatformService(repository, configuration, func(context.Context) (time.Time, error) {
		return testDate(2025, time.March, 1), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	input := businessdateData.BusinessDateDTO{
		Type: domain.BusinessDateTypeBusinessDate, Date: testDate(2025, time.March, 10),
	}
	if _, err := writeService.UpdateBusinessDate(ctx, input); err == nil {
		t.Fatal("COB save error was not returned")
	}
	if len(repository.values) != 0 {
		t.Fatalf("failed transaction left persisted dates: %#v", repository.values)
	}

	repository.failSaveFor = 0
	result, err := writeService.UpdateBusinessDate(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Changes) != 2 || !result.Changes[domain.BusinessDateTypeCOBDate].Equal(testDate(2025, time.March, 9)) {
		t.Fatalf("unexpected adjusted dates: %#v", result.Changes)
	}
	if len(repository.values) != 2 ||
		!repository.values[domain.BusinessDateTypeCOBDate].Date.Equal(testDate(2025, time.March, 9)) {
		t.Fatalf("unexpected persisted dates: %#v", repository.values)
	}
}

func TestBusinessDateDisabledAndReadFallback(t *testing.T) {
	ctx := context.Background()
	repository := newMemoryBusinessDateRepository()
	tenantDate := testDate(2025, time.March, 12)
	provider := func(context.Context) (time.Time, error) { return tenantDate, nil }
	writeService, err := NewBusinessDateWritePlatformService(repository, staticBusinessDateConfiguration{}, provider)
	if err != nil {
		t.Fatal(err)
	}
	_, err = writeService.UpdateBusinessDate(ctx, businessdateData.BusinessDateDTO{
		Type: domain.BusinessDateTypeBusinessDate, Date: tenantDate,
	})
	var actionErr interface{ Status() int }
	if !errors.As(err, &actionErr) || actionErr.Status() != 403 {
		t.Fatalf("expected forbidden business-date action, got %v", err)
	}

	readService, err := NewBusinessDateReadPlatformService(repository, mapper.BusinessDateMapper{}, staticBusinessDateConfiguration{}, provider)
	if err != nil {
		t.Fatal(err)
	}
	dates, err := readService.GetBusinessDates(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := map[domain.BusinessDateType]time.Time{
		domain.BusinessDateTypeBusinessDate: tenantDate,
		domain.BusinessDateTypeCOBDate:      tenantDate,
	}
	if !reflect.DeepEqual(dates, want) {
		t.Fatalf("got fallback dates %#v, want %#v", dates, want)
	}
}

func TestIncreaseBusinessDateUsesTenantDateWhenMissing(t *testing.T) {
	ctx := context.Background()
	repository := newMemoryBusinessDateRepository()
	tenantDate := testDate(2025, time.March, 12)
	writeService, err := NewBusinessDateWritePlatformService(
		repository,
		staticBusinessDateConfiguration{enabled: true},
		func(context.Context) (time.Time, error) { return tenantDate, nil },
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeService.IncreaseDateByTypeByOneDay(ctx, domain.BusinessDateTypeBusinessDate); err != nil {
		t.Fatal(err)
	}
	if !repository.values[domain.BusinessDateTypeBusinessDate].Date.Equal(testDate(2025, time.March, 13)) {
		t.Fatalf("unexpected increased date: %s", repository.values[domain.BusinessDateTypeBusinessDate].Date)
	}
}

func testDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
