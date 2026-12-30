package command

type StandingInstructionUpdateCommand struct{}

func (StandingInstructionUpdateCommand) EntityName() string { return "STANDINGINSTRUCTION" }

func (StandingInstructionUpdateCommand) ActionName() string { return "UPDATE" }
