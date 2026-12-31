// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/StandingInstructionItemReader.java
package executestandinginstructions

import (
	"log"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/service"
)

// StandingInstructionItemReader mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.StandingInstructionItemReader.
type StandingInstructionItemReader struct {
	pageSize                       int
	standingInstructionReadService service.StandingInstructionReadService

	page          []data.StandingInstructionData
	minAccountKey int64
	maxAccountKey int64
	lastPriority  *int
	lastID        *int64
	exhausted     bool
}

// NewStandingInstructionItemReader constructs a keyset-paged reader.
func NewStandingInstructionItemReader(pageSize int, readService service.StandingInstructionReadService) *StandingInstructionItemReader {
	return &StandingInstructionItemReader{
		pageSize:                       pageSize,
		standingInstructionReadService: readService,
	}
}

// BeforeStep initializes the partition's inclusive source account key range.
func (r *StandingInstructionItemReader) BeforeStep(ctx ExecutionContext) {
	r.minAccountKey = ctx.MinAccountKey
	r.maxAccountKey = ctx.MaxAccountKey
	r.lastPriority = nil
	r.lastID = nil
	r.exhausted = false
	r.page = nil
}

// Read returns the next due standing instruction, or nil when the partition is exhausted.
func (r *StandingInstructionItemReader) Read() (*data.StandingInstructionData, error) {
	if len(r.page) == 0 && !r.exhausted {
		if err := r.fetchNextPage(); err != nil {
			return nil, NewStandingInstructionReadException(r.minAccountKey, r.maxAccountKey, err)
		}
	}
	if len(r.page) == 0 {
		return nil, nil
	}
	item := r.page[0]
	r.page = r.page[1:]
	return &item, nil
}

func (r *StandingInstructionItemReader) fetchNextPage() error {
	nextPage, err := r.standingInstructionReadService.RetrieveDuePage(
		domain.StandingInstructionStatusActive.Value(),
		r.minAccountKey,
		r.maxAccountKey,
		r.lastPriority,
		r.lastID,
		r.pageSize,
	)
	if err != nil {
		return err
	}
	if len(nextPage) < r.pageSize {
		r.exhausted = true
	}
	if len(nextPage) == 0 {
		return nil
	}
	last := nextPage[len(nextPage)-1]
	if last.Priority != nil {
		p := int(last.Priority.ID)
		r.lastPriority = &p
	}
	r.lastID = last.ID
	r.page = append(r.page, nextPage...)
	log.Printf("debug: Read %d due standing instructions for accounts %d..%d", len(nextPage), r.minAccountKey, r.maxAccountKey)
	return nil
}
