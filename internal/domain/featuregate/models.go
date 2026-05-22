package featuregate

import "time"

type ConfigVariable struct {
	ID           string
	Key          string
	DefaultValue int
	Description  string
	Rules        []Rule
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Rule struct {
	ID       string
	Priority int
	Value    int
	Filter   Filter
}

type Filter struct {
	Inclusions RuleCriteria
	Exclusions RuleCriteria
}

type RuleCriteria struct {
	ProfileIDs []string
	Cohorts    []string
	Tiers      []string
}

type CheckResult struct {
	Allowed        bool
	ConfigKey      string
	EvaluatedValue int
	ProfileID      string
	Tier           string
}
