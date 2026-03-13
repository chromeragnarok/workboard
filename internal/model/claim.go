package model

type Claim struct {
	Version    int      `yaml:"version"`
	ClaimID    string   `yaml:"claim_id"`
	TicketID   string   `yaml:"ticket_id"`
	ActorID    string   `yaml:"actor_id"`
	ActorType  string   `yaml:"actor_type"`
	AcquiredAt string   `yaml:"acquired_at"`
	ExpiresAt  string   `yaml:"expires_at"`
	Intent     []string `yaml:"intent"`
	Status     string   `yaml:"status"`
}
