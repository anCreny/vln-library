package commands

import "encoding/json"

type Command struct {
	ID      string           `json:"id"`
	Dir     commandDirection `json:"dir"`
	Type    commandType      `json:"type"`
	Payload json.RawMessage  `json:"payload"`
}
