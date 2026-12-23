package hfp

import (
	"encoding/json"
	"fmt"
)

// Decode parses a payload of the form {"<event type>": {...}}.
func Decode(payload []byte) (EventType, Event, error) {
	var message map[EventType]Event
	if err := json.Unmarshal(payload, &message); err != nil {
		return "", Event{}, fmt.Errorf("decode HFP payload: %w", err)
	}
	if len(message) != 1 {
		return "", Event{}, fmt.Errorf("decode HFP payload: want 1 event, got %d", len(message))
	}

	for eventType, event := range message {
		return eventType, event, nil
	}
	panic("unreachable")
}
