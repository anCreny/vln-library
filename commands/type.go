package commands

type CommandType string

func (t CommandType) String() string {
	return string(t)
}

// команда ping

const CommandTypePing CommandType = "ping"
