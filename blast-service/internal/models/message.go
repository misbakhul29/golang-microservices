package models

// BroadcastJobMessage is used by the API handler to fan-out to the dispatcher
type BroadcastJobMessage struct {
	Target  string `json:"target"` // "all" or a specific email
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// EmailDeliveryMessage is used by the dispatcher to hand over individual emails to the delivery worker
type EmailDeliveryMessage struct {
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}
