package models

import (
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"time"
)

// Limit the exponent before expanding an untrusted decimal into a rational.
var unixSeconds = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]{1,3})?$`)

func (h *Heartbeat) UnmarshalJSON(data []byte) error {
	type fields Heartbeat
	input := struct {
		*fields
		Time      json.RawMessage `json:"time"`
		CreatedAt json.RawMessage `json:"created_at"`
	}{fields: (*fields)(h)}
	if err := json.Unmarshal(data, &input); err != nil {
		return err
	}
	if input.Time != nil {
		stamp, err := decodeHeartbeatTime(input.Time)
		if err != nil {
			return fmt.Errorf("time: %w", err)
		}
		h.Time = stamp
	}
	if input.CreatedAt != nil {
		stamp, err := decodeHeartbeatTime(input.CreatedAt)
		if err != nil {
			return fmt.Errorf("created_at: %w", err)
		}
		h.CreatedAt = stamp
	}
	return nil
}

func decodeHeartbeatTime(raw json.RawMessage) (time.Time, error) {
	value := string(raw)
	if len(raw) > 0 && raw[0] == '"' {
		if err := json.Unmarshal(raw, &value); err != nil {
			return time.Time{}, err
		}
	}
	return ParseHeartbeatTime(value)
}

// ParseHeartbeatTime accepts decimal Unix seconds and RFC 3339 timestamps.
func ParseHeartbeatTime(value string) (time.Time, error) {
	if len(value) > 64 || !unixSeconds.MatchString(value) {
		stamp, err := time.Parse(time.RFC3339Nano, value)
		return stamp.UTC(), err
	}

	// Preserve sub-millisecond precision for in-memory duration calculations.
	// The storage path truncates once, just before hashing.
	seconds, ok := new(big.Rat).SetString(value)
	if !ok {
		return time.Time{}, fmt.Errorf("invalid Unix seconds")
	}
	nanos := new(big.Int).Mul(seconds.Num(), big.NewInt(int64(time.Second)))
	nanos.Quo(nanos, seconds.Denom())
	if !nanos.IsInt64() {
		return time.Time{}, fmt.Errorf("Unix seconds out of range")
	}
	return time.Unix(0, nanos.Int64()).UTC(), nil
}
