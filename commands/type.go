package commands

type commandType string

type CommandTypesArray []commandType

func (t commandType) String() string {
	return string(t)
}

// команда ping

const CommandTypePing commandType = "ping"
