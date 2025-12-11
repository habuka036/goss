package system

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge/types"

	util2 "github.com/goss-org/goss/util"
)

type DefAWSEventBridge struct {
	ruleName string
	client   *eventbridge.Client
	system   *System
	config   util2.Config
	mu       sync.Mutex
	cached   bool
	rule     *types.Rule
	err      error
}

func NewDefAWSEventBridge(ctx context.Context, ruleName string, system *System, config util2.Config) AWSEventBridge {
	return &DefAWSEventBridge{
		ruleName: ruleName,
		system:   system,
		config:   config,
	}
}

func (d *DefAWSEventBridge) RuleName() string {
	return d.ruleName
}

func (d *DefAWSEventBridge) setup(ctx context.Context) error {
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

	// Create EventBridge client
	d.client = eventbridge.NewFromConfig(*awsConfig)

	// Describe rule
	input := &eventbridge.DescribeRuleInput{
		Name: &d.ruleName,
	}

	output, err := d.client.DescribeRule(ctx, input)
	if err != nil {
		d.err = handleAWSError(err, "AWSEventBridge", d.ruleName)
		return d.err
	}

	// Convert DescribeRuleOutput to Rule type
	d.rule = &types.Rule{
		Name:               output.Name,
		Arn:                output.Arn,
		EventPattern:       output.EventPattern,
		ScheduleExpression: output.ScheduleExpression,
		State:              output.State,
		Description:        output.Description,
		RoleArn:            output.RoleArn,
		ManagedBy:          output.ManagedBy,
		EventBusName:       output.EventBusName,
	}

	return nil
}

func (d *DefAWSEventBridge) Exists() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		// If error is nil (resource not found), return false
		if err == nil {
			return false, nil
		}
		// For other errors, return the error
		return false, err
	}
	return d.rule != nil, nil
}

func (d *DefAWSEventBridge) Enabled() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return false, err
	}
	if d.rule == nil {
		return false, nil
	}
	return d.rule.State == types.RuleStateEnabled, nil
}

func (d *DefAWSEventBridge) State() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.rule == nil {
		return "", nil
	}
	return string(d.rule.State), nil
}

func (d *DefAWSEventBridge) EventPattern() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.rule == nil || d.rule.EventPattern == nil {
		return "", nil
	}
	return *d.rule.EventPattern, nil
}

func (d *DefAWSEventBridge) ScheduleExpression() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.rule == nil || d.rule.ScheduleExpression == nil {
		return "", nil
	}
	return *d.rule.ScheduleExpression, nil
}
