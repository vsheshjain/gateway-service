package featuregate

import (
	"encoding/json"
	"time"

	fgdom "gateway-service/internal/domain/featuregate"
)

type VariableModel struct {
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Key          string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	DefaultValue int       `gorm:"not null"`
	Description  string    `gorm:"type:text"`
	CreatedAt    time.Time `gorm:"not null;default:now()"`
	UpdatedAt    time.Time `gorm:"not null;default:now()"`
}

func (VariableModel) TableName() string {
	return "config_variables"
}

type RuleModel struct {
	ID               string          `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ConfigVariableID string          `gorm:"type:uuid;not null;index:idx_cv_rule_priority,unique"`
	Priority         int             `gorm:"not null;index:idx_cv_rule_priority,unique"`
	Value            int             `gorm:"not null"`
	Filter           json.RawMessage `gorm:"type:jsonb;not null"`
	CreatedAt        time.Time       `gorm:"not null;default:now()"`
	UpdatedAt        time.Time       `gorm:"not null;default:now()"`
}

func (RuleModel) TableName() string {
	return "config_variable_rules"
}

type ConfigSnapshotRow struct {
	Key          string
	DefaultValue int
	Description  string
	RuleID       string
	Priority     int
	RuleValue    int
	Filter       json.RawMessage
}

func rowToDomain(rows []ConfigSnapshotRow) ([]fgdom.ConfigVariable, error) {
	byKey := map[string]*fgdom.ConfigVariable{}
	order := make([]string, 0)

	for _, row := range rows {
		cv, ok := byKey[row.Key]
		if !ok {
			cv = &fgdom.ConfigVariable{
				Key:          row.Key,
				DefaultValue: row.DefaultValue,
				Description:  row.Description,
				Rules:        []fgdom.Rule{},
			}
			byKey[row.Key] = cv
			order = append(order, row.Key)
		}

		if row.RuleID == "" {
			continue
		}

		filter, err := parseFilter(row.Filter)
		if err != nil {
			return nil, err
		}

		cv.Rules = append(cv.Rules, fgdom.Rule{
			ID:       row.RuleID,
			Priority: row.Priority,
			Value:    row.RuleValue,
			Filter:   filter,
		})
	}

	out := make([]fgdom.ConfigVariable, 0, len(order))
	for _, key := range order {
		out = append(out, *byKey[key])
	}
	return out, nil
}

func parseFilter(raw json.RawMessage) (fgdom.Filter, error) {
	if len(raw) == 0 {
		return fgdom.Filter{}, nil
	}

	var filter fgdom.Filter
	if err := json.Unmarshal(raw, &filter); err != nil {
		return fgdom.Filter{}, err
	}
	return filter, nil
}
