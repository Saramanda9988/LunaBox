package steamutils

import "time"

// One user-socket connection is one lease: prepare -> started -> finished.
// Separate replies ensure no launch precedes restore and no network upload delays exit.
type SessionMessage struct {
	Op         string    `json:"op"`
	Game       string    `json:"game,omitempty"`   // optional legacy --game argument
	AppID      string    `json:"app_id,omitempty"` // native or normalized shortcut app ID
	Executable string    `json:"executable,omitempty"`
	At         time.Time `json:"at,omitzero"`
	Seconds    int       `json:"seconds,omitempty"`
}

type SessionReply struct {
	Error   string `json:"error,omitempty"`
	Skip    bool   `json:"skip,omitempty"`    // safe to launch without tracking; no restore in progress
	Process string `json:"process,omitempty"` // Proton game executable to observe, when known
}
