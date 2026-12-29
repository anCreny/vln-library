package commands

type commandType string

func (t commandType) String() string {
	return string(t)
}

// команда ping

const CommandTypePing commandType = "ping"
