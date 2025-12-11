package resource

import (
	"context"
	"testing"
	"testing/quick"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// **Feature: aws-resources, Property 1: AWSリソース設定の取得**
// **Validates: Requirements 4.1**
func TestProperty_AWSEventBridgeResourceRetrieval(t *testing.T) {
	f := func(ruleName string, exists bool, enabled bool, state string) bool {
		// Ensure valid inputs
		if ruleName == "" {
			ruleName = "test-rule"
		}
		if state == "" {
			state = "ENABLED"
		}

		// Create mock system
		sys := &system.System{
			NewAWSEventBridge: func(ctx context.Context, rn string, s *system.System, config util.Config) system.AWSEventBridge {
				return &mockAWSEventBridge{
					ruleName:           rn,
					exists:             exists,
					enabled:            enabled,
					state:              state,
					eventPattern:       `{"source":["aws.ec2"]}`,
					scheduleExpression: "",
				}
			},
		}

		// Create resource
		eventBridge := &AWSEventBridge{
			id:     ruleName,
			Exists: exists,
		}

		// Validate - this tests that we can retrieve configuration
		results := eventBridge.Validate(sys)

		// Property: For any AWS EventBridge rule, the system should be able to retrieve
		// configuration data or return a clear error
		return len(results) > 0
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Error(err)
	}
}

// **Feature: aws-resources, Property 2: リソースプロパティの検証**
// **Validates: Requirements 4.2, 4.5**
func TestProperty_AWSEventBridgePropertyValidation(t *testing.T) {
	f := func(enabled bool, state string) bool {
		// Ensure valid inputs
		if state == "" {
			state = "ENABLED"
		}

		// Create mock system that returns the same values
		sys := &system.System{
			NewAWSEventBridge: func(ctx context.Context, rn string, s *system.System, config util.Config) system.AWSEventBridge {
				return &mockAWSEventBridge{
					ruleName:           rn,
					exists:             true,
					enabled:            enabled,
					state:              state,
					eventPattern:       `{"source":["aws.ec2"]}`,
					scheduleExpression: "",
				}
			},
		}

		// Create resource with matching expected values
		eventBridge := &AWSEventBridge{
			id:      "test-rule",
			Exists:  true,
			Enabled: enabled,
			State:   state,
		}

		// Validate
		results := eventBridge.Validate(sys)

		// Property: For any AWS EventBridge resource and its properties,
		// when expected values match actual values, validation should succeed
		for _, result := range results {
			if result.Result != SUCCESS {
				return false
			}
		}

		return true
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Error(err)
	}
}

// **Feature: aws-resources, Property 4: イベントパターンとスケジュール式の検証**
// **Validates: Requirements 4.3, 4.4**
func TestProperty_AWSEventBridgePatternValidation(t *testing.T) {
	// This property tests that event patterns and schedule expressions are validated correctly
	f := func(hasEventPattern bool, hasSchedule bool) bool {
		var eventPattern, scheduleExpression string

		if hasEventPattern {
			eventPattern = `{"source":["aws.ec2"],"detail-type":["EC2 Instance State-change Notification"]}`
		}
		if hasSchedule {
			scheduleExpression = "rate(5 minutes)"
		}

		// Create mock system
		sys := &system.System{
			NewAWSEventBridge: func(ctx context.Context, rn string, s *system.System, config util.Config) system.AWSEventBridge {
				return &mockAWSEventBridge{
					ruleName:           rn,
					exists:             true,
					enabled:            true,
					state:              "ENABLED",
					eventPattern:       eventPattern,
					scheduleExpression: scheduleExpression,
				}
			},
		}

		// Create resource with matching expected values
		eventBridge := &AWSEventBridge{
			id:     "test-rule",
			Exists: true,
		}

		if hasEventPattern {
			eventBridge.EventPattern = eventPattern
		}
		if hasSchedule {
			eventBridge.Schedule = scheduleExpression
		}

		// Validate
		results := eventBridge.Validate(sys)

		// Property: For any AWS EventBridge rule with event patterns or schedule expressions,
		// validation should correctly evaluate these properties
		for _, result := range results {
			if (result.Property == "event-pattern" || result.Property == "schedule") && result.Result != SUCCESS {
				return false
			}
		}

		return true
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Error(err)
	}
}
