package command

type StandingInstructionDeleteCommand struct{}

func (StandingInstructionDeleteCommand) EntityName() string { return "STANDINGINSTRUCTION" }

func (StandingInstructionDeleteCommand) ActionName() string { return "DELETE" }
