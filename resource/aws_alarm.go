package resource

import (
	"context"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

type AWSAlarm struct {
	Title              string  `json:"title,omitempty" yaml:"title,omitempty"`
	Meta               meta    `json:"meta,omitempty" yaml:"meta,omitempty"`
	id                 string  `json:"-" yaml:"-"`
	AlarmName          string  `json:"alarm-name,omitempty" yaml:"alarm-name,omitempty"`
	Exists             matcher `json:"exists" yaml:"exists"`
	State              matcher `json:"state,omitempty" yaml:"state,omitempty"`
	MetricName         matcher `json:"metric-name,omitempty" yaml:"metric-name,omitempty"`
	ComparisonOperator matcher `json:"comparison-operator,omitempty" yaml:"comparison-operator,omitempty"`
	Threshold          matcher `json:"threshold,omitempty" yaml:"threshold,omitempty"`
	ActionsEnabled     matcher `json:"actions-enabled,omitempty" yaml:"actions-enabled,omitempty"`
	Skip               bool    `json:"skip,omitempty" yaml:"skip,omitempty"`
}

const (
	AWSAlarmResourceKey  = "aws-alarm"
	AWSAlarmResourceName = "AWSAlarm"
)

func init() {
	registerResource(AWSAlarmResourceKey, &AWSAlarm{})
}

func (a *AWSAlarm) ID() string {
	if a.AlarmName != "" && a.AlarmName != a.id {
		return a.id + ": " + a.AlarmName
	}
	return a.id
}

func (a *AWSAlarm) SetID(id string)  { a.id = id }
func (a *AWSAlarm) SetSkip()         { a.Skip = true }
func (a *AWSAlarm) TypeKey() string  { return AWSAlarmResourceKey }
func (a *AWSAlarm) TypeName() string { return AWSAlarmResourceName }
func (a *AWSAlarm) GetTitle() string { return a.Title }
func (a *AWSAlarm) GetMeta() meta    { return a.Meta }

func (a *AWSAlarm) GetAlarmName() string {
	if a.AlarmName != "" {
		return a.AlarmName
	}
	return a.id
}

func (a *AWSAlarm) Validate(sys *system.System) []TestResult {
	ctx := context.WithValue(context.Background(), idKey{}, a.ID())
	skip := a.Skip
	sysAlarm := sys.NewAWSAlarm(ctx, a.GetAlarmName(), sys, util.Config{})

	var results []TestResult
	results = append(results, ValidateValue(a, "exists", a.Exists, sysAlarm.Exists, skip))
	if shouldSkip(results) {
		skip = true
	}
	if a.State != nil {
		results = append(results, ValidateValue(a, "state", a.State, sysAlarm.State, skip))
	}
	if a.MetricName != nil {
		results = append(results, ValidateValue(a, "metric-name", a.MetricName, sysAlarm.MetricName, skip))
	}
	if a.ComparisonOperator != nil {
		results = append(results, ValidateValue(a, "comparison-operator", a.ComparisonOperator, sysAlarm.ComparisonOperator, skip))
	}
	if a.Threshold != nil {
		results = append(results, ValidateValue(a, "threshold", a.Threshold, sysAlarm.Threshold, skip))
	}
	if a.ActionsEnabled != nil {
		results = append(results, ValidateValue(a, "actions-enabled", a.ActionsEnabled, sysAlarm.ActionsEnabled, skip))
	}
	return results
}

func NewAWSAlarm(sysAlarm system.AWSAlarm, config util.Config) (*AWSAlarm, error) {
	alarmName := sysAlarm.AlarmName()
	exists, err := sysAlarm.Exists()
	if err != nil {
		return nil, err
	}

	alarm := &AWSAlarm{
		id:     alarmName,
		Exists: exists,
	}

	if !contains(config.IgnoreList, "state") {
		if state, err := sysAlarm.State(); err == nil {
			alarm.State = state
		}
	}
	if !contains(config.IgnoreList, "metric-name") {
		if metricName, err := sysAlarm.MetricName(); err == nil {
			alarm.MetricName = metricName
		}
	}
	if !contains(config.IgnoreList, "comparison-operator") {
		if comparisonOperator, err := sysAlarm.ComparisonOperator(); err == nil {
			alarm.ComparisonOperator = comparisonOperator
		}
	}
	if !contains(config.IgnoreList, "threshold") {
		if threshold, err := sysAlarm.Threshold(); err == nil {
			alarm.Threshold = threshold
		}
	}
	if !contains(config.IgnoreList, "actions-enabled") {
		if actionsEnabled, err := sysAlarm.ActionsEnabled(); err == nil {
			alarm.ActionsEnabled = actionsEnabled
		}
	}

	return alarm, nil
}
