package service

import (
	"context"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

// WorkingDaysData mirrors org.apache.fineract.organisation.workingdays.data.WorkingDaysData.
type WorkingDaysData struct {
	ID                         int64  `json:"id"`
	Recurrence                 string `json:"recurrence"`
	RepaymentRescheduleType    int16  `json:"repaymentRescheduleType"`
	ExtendTermForDailyRepay    bool   `json:"extendTermForDailyRepayments"`
	ExtendTermForHolidayRepay  bool   `json:"extendTermForHolidayRepayment"`
}

var rruleDayMap = map[string]time.Weekday{
	"SU": time.Sunday,
	"MO": time.Monday,
	"TU": time.Tuesday,
	"WE": time.Wednesday,
	"TH": time.Thursday,
	"FR": time.Friday,
	"SA": time.Saturday,
}

// IsWorkingDay evaluates an RFC 5545 BYDAY recurrence rule (e.g. FREQ=WEEKLY;INTERVAL=1;BYDAY=MO,TU,WE,TH,FR).
func IsWorkingDay(recurrence string, day time.Time) bool {
	for _, part := range strings.Split(strings.ToUpper(recurrence), ";") {
		if strings.HasPrefix(part, "BYDAY=") {
			list := strings.TrimPrefix(part, "BYDAY=")
			for _, code := range strings.Split(list, ",") {
				if wd, ok := rruleDayMap[strings.TrimSpace(code)]; ok && wd == day.Weekday() {
					return true
				}
			}
			return false
		}
	}
	return true
}

// WorkingDaysService manages the tenant working-days calendar rule.
type WorkingDaysService struct {
	store *postgres.Store
}

func NewWorkingDaysService(store *postgres.Store) *WorkingDaysService {
	return &WorkingDaysService{store: store}
}

func (s *WorkingDaysService) Retrieve(ctx context.Context) (*WorkingDaysData, error) {
	row, err := s.store.Query.GetWorkingDays(ctx)
	if err != nil {
		return nil, err
	}
	return &WorkingDaysData{
		ID:                        row.ID,
		Recurrence:                row.Recurrence,
		RepaymentRescheduleType:   row.RepaymentReschedulingEnum,
		ExtendTermForDailyRepay:   row.ExtendTermDailyRepayments,
		ExtendTermForHolidayRepay: row.ExtendTermHolidayRepayment,
	}, nil
}

func (s *WorkingDaysService) Update(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasUpdatePermission("WORKINGDAYS"); err != nil {
		return nil, err
	}
	cur, err := s.store.Query.GetWorkingDays(ctx)
	if err != nil {
		return nil, err
	}
	rec := cur.Recurrence
	if cmd.HasParameter("recurrence") {
		v := cmd.ExtractString("recurrence")
		if v == "" {
			return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.workingdays.recurrence.cannot.be.blank", "recurrence cannot be blank.", "recurrence"),
			}}
		}
		rec = v
	}
	resched := cur.RepaymentReschedulingEnum
	if v := cmd.ExtractIntegerSansLocale("repaymentRescheduleType"); v != nil {
		resched = int16(*v)
	}
	extDaily := cur.ExtendTermDailyRepayments
	if b := cmd.ExtractBoolean("extendTermForDailyRepayments"); b != nil {
		extDaily = *b
	}
	extHoliday := cur.ExtendTermHolidayRepayment
	if b := cmd.ExtractBoolean("extendTermForHolidayRepayment"); b != nil {
		extHoliday = *b
	}
	if err := s.store.Query.UpdateWorkingDays(ctx, postgres.UpdateWorkingDaysParams{
		Recurrence:                 rec,
		RepaymentReschedulingEnum:  resched,
		ExtendTermDailyRepayments:  extDaily,
		ExtendTermHolidayRepayment: extHoliday,
	}); err != nil {
		return nil, err
	}
	id := int64(1)
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}
