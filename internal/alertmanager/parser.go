package alertmanager

import (
	"encoding/json"
	"fmt"
	"os"
)

func LoadPayloadFromFile(path string) (*Payload, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read alertmanager payload file: %w", err)
	}

	var payload Payload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal alertmanager payload: %w", err)
	}

	return &payload, nil
}
