package featuregate

import (
	"encoding/json"

	fgdom "gateway-service/internal/domain/featuregate"
)

type SeedRule struct {
	Priority int
	Value    int
	Filter   fgdom.Filter
}

type SeedBundle struct {
	Key          string
	DefaultValue int
	Description  string
	Rules        []SeedRule
}

func DefaultSeed() []SeedBundle {
	return []SeedBundle{
		{
			Key:          "block_inference_for_users",
			DefaultValue: 0,
			Description:  "Block inference-style agent endpoints when value is 1",
			Rules: []SeedRule{
				{
					Priority: 200,
					Value:    0,
					Filter: fgdom.Filter{
						Inclusions: fgdom.RuleCriteria{
							ProfileIDs: []string{"profile001"},
						},
					},
				},
				{
					Priority: 100,
					Value:    1,
					Filter: fgdom.Filter{
						Inclusions: fgdom.RuleCriteria{
							Cohorts: []string{"under_18"},
						},
					},
				},
			},
		},
		{
			Key:          "speech_to_text_enabled",
			DefaultValue: 1,
			Description:  "Speech endpoints enabled when value is 1",
			Rules: []SeedRule{
				{
					Priority: 100,
					Value:    0,
					Filter: fgdom.Filter{
						Inclusions: fgdom.RuleCriteria{
							Cohorts: []string{"speech_disabled"},
						},
					},
				},
			},
		},
		{
			Key:          "max_translation_batch_size",
			DefaultValue: 100,
			Description:  "Numeric limit example (not bound to routes in phase 5)",
		},
	}
}

func MustMarshalFilter(filter fgdom.Filter) json.RawMessage {
	raw, err := json.Marshal(filter)
	if err != nil {
		panic(err)
	}
	return raw
}
