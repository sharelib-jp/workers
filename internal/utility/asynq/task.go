package asynq

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

const (
	TypeUtilityEcho      = "sharelib:utility:echo"
	TypeUtilityPing      = "sharelib:utility:ping"
	TypeUtilityLongSleep = "sharelib:utility:longsleep"
)

type EchoPayload struct {
	Message string `json:"message"`
}

func CreateUtilityEchoTask(message string) (*asynq.Task, error) {
	payload, err := json.Marshal(EchoPayload{Message: message})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeUtilityEcho, payload), nil
}

func CreateUtilityPingTask() *asynq.Task {
	return asynq.NewTask(TypeUtilityPing, []byte(`{}`))
}

func CreateUtilityLongSleepTask() *asynq.Task {
	return asynq.NewTask(TypeUtilityLongSleep, []byte(`{}`))
}
