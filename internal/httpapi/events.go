package httpapi

// carry message events across the socket
type messageEvent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// struct for snapshots and change events
type presenceEvent struct {
	Type         string   `json:"type"`
	Participants []string `json:"participants"`
}
