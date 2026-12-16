package vote

import (
	"errors"
	"testing"
)

func TestParseAcceptsOnlyValidVotes(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    Vote
		wantErr bool
	}{
		{name: "vote a", in: `{"voter_id":"abc123","vote":"a"}`, want: Vote{VoterID: "abc123", Vote: "a"}},
		{name: "vote b", in: `{"voter_id":"abc123","vote":"b"}`, want: Vote{VoterID: "abc123", Vote: "b"}},
		{name: "extra fields ignored", in: `{"voter_id":"x","vote":"a","ts":1}`, want: Vote{VoterID: "x", Vote: "a"}},
		{name: "not JSON", in: `a`, wantErr: true},
		{name: "empty message", in: ``, wantErr: true},
		{name: "JSON null", in: `null`, wantErr: true},
		{name: "JSON array", in: `["x","a"]`, wantErr: true},
		{name: "trailing data", in: `{"voter_id":"x","vote":"a"} extra`, wantErr: true},
		{name: "wrong type", in: `{"voter_id":1,"vote":"a"}`, wantErr: true},
		{name: "missing voter_id", in: `{"vote":"a"}`, wantErr: true},
		{name: "empty voter_id", in: `{"voter_id":"","vote":"a"}`, wantErr: true},
		{name: "blank voter_id", in: `{"voter_id":"  ","vote":"a"}`, wantErr: true},
		{name: "missing vote", in: `{"voter_id":"x"}`, wantErr: true},
		{name: "unknown option", in: `{"voter_id":"x","vote":"c"}`, wantErr: true},
		{name: "upper case option", in: `{"voter_id":"x","vote":"A"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.in))

			if tt.wantErr {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("Parse(%q) error = %v, want ErrInvalid", tt.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}
