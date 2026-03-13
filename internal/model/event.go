package model

type Event struct {
	Version   int            `yaml:"version"`
	EventID   string         `yaml:"event_id"`
	TicketID  string         `yaml:"ticket_id"`
	Timestamp string         `yaml:"timestamp"`
	Actor     EventActor     `yaml:"actor"`
	Kind      string         `yaml:"kind"`
	Summary   string         `yaml:"summary"`
	Payload   map[string]any `yaml:"payload"`
}

type EventActor struct {
	ID   string `yaml:"id"`
	Type string `yaml:"type"`
}
