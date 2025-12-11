package system

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"

	util2 "github.com/goss-org/goss/util"
)

type DefAWSAlarm struct {
	alarmName string
	client    *cloudwatch.Client
	system    *System
	config    util2.Config
	mu        sync.Mutex
	cached    bool
	alarm     *types.MetricAlarm
	err       error
}

func NewDefAWSAlarm(ctx context.Context, alarmName string, system *System, config util2.Config) AWSAlarm {
	return &DefAWSAlarm{
		alarmName: alarmName,
		system:    system,
		config:    config,
	}
}

func (d *DefAWSAlarm) AlarmName() string {
	return d.alarmName
}

func (d *DefAWSAlarm) setup(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cached {
		return d.err
	}
	d.cached = true

	// Get AWS config
	awsConfig, err := d.system.GetAWSConfig(ctx, d.config)
	if err != nil {
		d.err = err
		return d.err
	}

	// Create CloudWatch client
	d.client = cloudwatch.NewFromConfig(*awsConfig)

	// Get alarm details
	input := &cloudwatch.DescribeAlarmsInput{
		AlarmNames: []string{d.alarmName},
	}

	output, err := d.client.DescribeAlarms(ctx, input)
	if err != nil {
		d.err = handleAWSError(err, "AWSAlarm", d.alarmName)
		return d.err
	}

	if len(output.MetricAlarms) == 0 {
		// Alarm not found - this is not an error, just means it doesn't exist
		d.alarm = nil
		return nil
	}

	d.alarm = &output.MetricAlarms[0]
	return nil
}

func (d *DefAWSAlarm) Exists() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		// If error is nil (resource not found), return false
		if err == nil {
			return false, nil
		}
		// For other errors, return the error
		return false, err
	}
	return d.alarm != nil, nil
}

func (d *DefAWSAlarm) State() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.alarm == nil {
		return "", nil
	}
	return string(d.alarm.StateValue), nil
}

func (d *DefAWSAlarm) MetricName() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.alarm == nil || d.alarm.MetricName == nil {
		return "", nil
	}
	return *d.alarm.MetricName, nil
}

func (d *DefAWSAlarm) ComparisonOperator() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.alarm == nil {
		return "", nil
	}
	return string(d.alarm.ComparisonOperator), nil
}

func (d *DefAWSAlarm) Threshold() (float64, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return 0, err
	}
	if d.alarm == nil || d.alarm.Threshold == nil {
		return 0, nil
	}
	return *d.alarm.Threshold, nil
}

func (d *DefAWSAlarm) ActionsEnabled() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return false, err
	}
	if d.alarm == nil || d.alarm.ActionsEnabled == nil {
		return false, nil
	}
	return *d.alarm.ActionsEnabled, nil
}
