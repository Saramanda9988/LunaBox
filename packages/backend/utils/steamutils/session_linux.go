package steamutils

import "time"

// One user-socket connection is one lease: prepare -> started -> finished.
// Separate replies ensure no launch precedes restore and no network upload delays exit.
type SessionMessage struct {
	Op      string    `json:"op"`
	Game    string    `json:"game,omitempty"`
	At      time.Time `json:"at,omitzero"`
	Seconds int       `json:"seconds,omitempty"`
}

type SessionReply struct {
	Error   string `json:"error,omitempty"`
	Process string `json:"process,omitempty"` // Proton game executable to observe, when known
}
