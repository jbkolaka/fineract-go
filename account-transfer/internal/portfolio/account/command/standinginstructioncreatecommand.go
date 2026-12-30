package command

// StandingInstructionCreateCommand mirrors the Java command.
type StandingInstructionCreateCommand struct{}

func (StandingInstructionCreateCommand) EntityName() string { return "STANDINGINSTRUCTION" }

func (StandingInstructionCreateCommand) ActionName() string { return "CREATE" }
