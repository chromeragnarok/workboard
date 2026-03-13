package model

type TicketDocument struct {
	Frontmatter        TicketFrontmatter
	Summary            string
	AcceptanceCriteria []string
}

type TicketFrontmatter struct {
	ID           string   `yaml:"id"`
	Title        string   `yaml:"title"`
	Status       string   `yaml:"status"`
	Priority     string   `yaml:"priority"`
	CreatedAt    string   `yaml:"created_at"`
	UpdatedAt    string   `yaml:"updated_at"`
	Requester    string   `yaml:"requester"`
	Owner        string   `yaml:"owner"`
	Labels       []string `yaml:"labels"`
	Dependencies []string `yaml:"dependencies"`
	BlockedBy    []string `yaml:"blocked_by"`
	Parent       string   `yaml:"parent"`
	Children     []string `yaml:"children"`
	Spec         string   `yaml:"spec"`
	Plan         string   `yaml:"plan"`
	Result       string   `yaml:"result"`
}

type MarkdownDocument struct {
	TicketID string `yaml:"ticket_id"`
	Title    string `yaml:"title"`
	Body     string
}
