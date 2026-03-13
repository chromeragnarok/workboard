package model

type ProjectConfig struct {
	Version      int           `yaml:"version"`
	ProjectID    string        `yaml:"project_id"`
	Statuses     []string      `yaml:"statuses"`
	Priorities   []string      `yaml:"priorities"`
	ClaimPolicy  ClaimPolicy   `yaml:"claim_policy"`
	WritePolicy  WritePolicy   `yaml:"write_policy"`
	IndexSetting IndexSettings `yaml:"index_settings"`
}

type ClaimPolicy struct {
	DefaultTTLMinutes       int `yaml:"default_ttl_minutes"`
	MaxImplementationClaims int `yaml:"max_implementation_claims"`
}

type WritePolicy struct {
	PreferAppendOnlyEvents bool `yaml:"prefer_append_only_events"`
}

type IndexSettings struct {
	Enabled bool `yaml:"enabled"`
}
