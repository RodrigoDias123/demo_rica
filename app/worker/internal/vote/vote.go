// Package vote defines a vote and how to read one from a queue message.
package vote

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ErrInvalid is wrapped by every error that Parse returns.
var ErrInvalid = errors.New("invalid vote")

// Vote is one vote as the vote service writes it to Redis:
// {"voter_id": "...", "vote": "a"}.
type Vote struct {
	VoterID string `json:"voter_id"`
	Vote    string `json:"vote"`
}

// Parse decodes a queue message. It returns an error wrapping ErrInvalid
// when the message is not JSON, voter_id is empty, or vote is not "a" or "b".
func Parse(data []byte) (Vote, error) {
	var v Vote
	if err := json.Unmarshal(data, &v); err != nil {
		return Vote{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if strings.TrimSpace(v.VoterID) == "" {
		return Vote{}, fmt.Errorf("%w: voter_id is empty", ErrInvalid)
	}
	if v.Vote != "a" && v.Vote != "b" {
		return Vote{}, fmt.Errorf("%w: vote is %q, want \"a\" or \"b\"", ErrInvalid, v.Vote)
	}
	return v, nil
}
