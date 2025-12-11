package resource

import (
	"context"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

type AWSEventBridge struct {
	Title        string  `json:"title,omitempty" yaml:"title,omitempty"`
	Meta         meta    `json:"meta,omitempty" yaml:"meta,omitempty"`
	id           string  `json:"-" yaml:"-"`
	RuleName     string  `json:"rule-name,omitempty" yaml:"rule-name,omitempty"`
	Exists       matcher `json:"exists" yaml:"exists"`
	Enabled      matcher `json:"enabled,omitempty" yaml:"enabled,omitempty"`
	State        matcher `json:"state,omitempty" yaml:"state,omitempty"`
	EventPattern matcher `json:"event-pattern,omitempty" yaml:"event-pattern,omitempty"`
	Schedule     matcher `json:"schedule,omitempty" yaml:"schedule,omitempty"`
	Skip         bool    `json:"skip,omitempty" yaml:"skip,omitempty"`
}

const (
	AWSEventBridgeResourceKey  = "aws-eventbridge"
	AWSEventBridgeResourceName = "AWSEventBridge"
)

func init() {
	registerResource(AWSEventBridgeResourceKey, &AWSEventBridge{})
}

func (a *AWSEventBridge) ID() string {
	if a.RuleName != "" && a.RuleName != a.id {
		return a.id + ": " + a.RuleName
	}
	return a.id
}

func (a *AWSEventBridge) SetID(id string)  { a.id = id }
func (a *AWSEventBridge) SetSkip()         { a.Skip = true }
func (a *AWSEventBridge) TypeKey() string  { return AWSEventBridgeResourceKey }
func (a *AWSEventBridge) TypeName() string { return AWSEventBridgeResourceName }
func (a *AWSEventBridge) GetTitle() string { return a.Title }
func (a *AWSEventBridge) GetMeta() meta    { return a.Meta }

func (a *AWSEventBridge) GetRuleName() string {
	if a.RuleName != "" {
		return a.RuleName
	}
	return a.id
}

func (a *AWSEventBridge) Validate(sys *system.System) []TestResult {
	ctx := context.WithValue(context.Background(), idKey{}, a.ID())
	skip := a.Skip
	sysEventBridge := sys.NewAWSEventBridge(ctx, a.GetRuleName(), sys, util.Config{})

	var results []TestResult
	results = append(results, ValidateValue(a, "exists", a.Exists, sysEventBridge.Exists, skip))
	if shouldSkip(results) {
		skip = true
	}
	if a.Enabled != nil {
		results = append(results, ValidateValue(a, "enabled", a.Enabled, sysEventBridge.Enabled, skip))
	}
	if a.State != nil {
		results = append(results, ValidateValue(a, "state", a.State, sysEventBridge.State, skip))
	}
	if a.EventPattern != nil {
		results = append(results, ValidateValue(a, "event-pattern", a.EventPattern, sysEventBridge.EventPattern, skip))
	}
	if a.Schedule != nil {
		results = append(results, ValidateValue(a, "schedule", a.Schedule, sysEventBridge.ScheduleExpression, skip))
	}
	return results
}

func NewAWSEventBridge(sysEventBridge system.AWSEventBridge, config util.Config) (*AWSEventBridge, error) {
	ruleName := sysEventBridge.RuleName()
	exists, err := sysEventBridge.Exists()
	if err != nil {
		return nil, err
	}

	eventBridge := &AWSEventBridge{
		id:     ruleName,
		Exists: exists,
	}

	if !contains(config.IgnoreList, "enabled") {
		if enabled, err := sysEventBridge.Enabled(); err == nil {
			eventBridge.Enabled = enabled
		}
	}
	if !contains(config.IgnoreList, "state") {
		if state, err := sysEventBridge.State(); err == nil {
			eventBridge.State = state
		}
	}
	if !contains(config.IgnoreList, "event-pattern") {
		if eventPattern, err := sysEventBridge.EventPattern(); err == nil {
			eventBridge.EventPattern = eventPattern
		}
	}
	if !contains(config.IgnoreList, "schedule") {
		if schedule, err := sysEventBridge.ScheduleExpression(); err == nil {
			eventBridge.Schedule = schedule
		}
	}

	return eventBridge, nil
}
