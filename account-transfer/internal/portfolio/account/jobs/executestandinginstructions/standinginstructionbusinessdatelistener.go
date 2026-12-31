// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/StandingInstructionBusinessDateListener.java
package executestandinginstructions

// ActionContext represents the date context used during job execution.
type ActionContext string

const (
	ActionContextDefault ActionContext = "DEFAULT"
	ActionContextCOB     ActionContext = "COB"
)

// ActionContextSetter updates the current execution date context.
type ActionContextSetter func(ActionContext)

// StandingInstructionBusinessDateListener mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.StandingInstructionBusinessDateListener.
type StandingInstructionBusinessDateListener struct {
	setActionContext ActionContextSetter
}

// NewStandingInstructionBusinessDateListener constructs a listener using setActionContext.
func NewStandingInstructionBusinessDateListener(setActionContext ActionContextSetter) *StandingInstructionBusinessDateListener {
	return &StandingInstructionBusinessDateListener{setActionContext: setActionContext}
}

// BeforeStep switches to the default business date context.
func (l *StandingInstructionBusinessDateListener) BeforeStep() {
	if l != nil && l.setActionContext != nil {
		l.setActionContext(ActionContextDefault)
	}
}

// AfterStep restores the COB date context.
func (l *StandingInstructionBusinessDateListener) AfterStep() {
	if l != nil && l.setActionContext != nil {
		l.setActionContext(ActionContextCOB)
	}
}
