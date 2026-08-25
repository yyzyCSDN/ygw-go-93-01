package alarm

import (
	"encoding/json"

	"waterbooster/internal/model"
)

func EncodePump(status model.PumpStatus) ([]byte, error) {
	return json.Marshal(status)
}

func DecodePump(data []byte) (model.PumpStatus, error) {
	var status model.PumpStatus
	err := json.Unmarshal(data, &status)
	return status, err
}

func EncodeAlarm(record model.AlarmRecord) ([]byte, error) {
	return json.Marshal(record)
}
