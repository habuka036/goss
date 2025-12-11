package resource

import (
	"context"
	"testing"
	"testing/quick"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// **Feature: aws-resources, Property 1: AWSリソース設定の取得**
// **Validates: Requirements 5.1**
func TestProperty_AWSAlarmResourceRetrieval(t *testing.T) {
	f := func(alarmName string, exists bool, state string, metricName string, threshold float64) bool {
		// Ensure valid inputs
		if alarmName == "" {
			alarmName = "test-alarm"
		}
		if state == "" {
			state = "OK"
		}
		if metricName == "" {
			metricName = "CPUUtilization"
		}
		if threshold < 0 {
			threshold = 0
		}
		if threshold > 100 {
			threshold = 100
		}

		// Create mock system
		sys := &system.System{
			NewAWSAlarm: func(ctx context.Context, an string, s *system.System, config util.Config) system.AWSAlarm {
				return &mockAWSAlarm{
					alarmName:          an,
					exists:             exists,
					state:              state,
					metricName:         metricName,
					comparisonOperator: "GreaterThanThreshold",
					threshold:          threshold,
					actionsEnabled:     true,
				}
			},
		}

		// Create resource
		alarm := &AWSAlarm{
			id:     alarmName,
			Exists: exists,
		}

		// Validate - this tests that we can retrieve configuration
		results := alarm.Validate(sys)

		// Property: For any AWS CloudWatch Alarm, the system should be able to retrieve
		// configuration data or return a clear error
		return len(results) > 0
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Error(err)
	}
}

// **Feature: aws-resources, Property 2: リソースプロパティの検証**
// **Validates: Requirements 5.2, 5.3, 5.4, 5.6**
func TestProperty_AWSAlarmPropertyValidation(t *testing.T) {
	f := func(state string, metricName string, comparisonOperator string, actionsEnabled bool) bool {
		// Ensure valid inputs
		if state == "" {
			state = "OK"
		}
		if metricName == "" {
			metricName = "CPUUtilization"
		}
		if comparisonOperator == "" {
			comparisonOperator = "GreaterThanThreshold"
		}

		// Create mock system that returns the same values
		sys := &system.System{
			NewAWSAlarm: func(ctx context.Context, an string, s *system.System, config util.Config) system.AWSAlarm {
				return &mockAWSAlarm{
					alarmName:          an,
					exists:             true,
					state:              state,
					metricName:         metricName,
					comparisonOperator: comparisonOperator,
					threshold:          80.0,
					actionsEnabled:     actionsEnabled,
				}
			},
		}

		// Create resource with matching expected values
		alarm := &AWSAlarm{
			id:                 "test-alarm",
			Exists:             true,
			State:              state,
			MetricName:         metricName,
			ComparisonOperator: comparisonOperator,
			ActionsEnabled:     actionsEnabled,
		}

		// Validate
		results := alarm.Validate(sys)

		// Property: For any AWS CloudWatch Alarm resource and its properties,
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

// **Feature: aws-resources, Property 3: Matcherを使用した複雑な値の検証**
// **Validates: Requirements 5.5**
func TestProperty_AWSAlarmMatcherValidation(t *testing.T) {
	// This property tests that matchers work correctly for Alarm properties
	// We test with threshold using numeric matchers
	f := func(thresholdInt uint16) bool {
		// Use uint16 to ensure positive values in a reasonable range
		threshold := float64(thresholdInt)
		if threshold > 10000 {
			threshold = 100.0
		}

		// Create mock system that returns the SAME threshold value
		sys := &system.System{
			NewAWSAlarm: func(ctx context.Context, an string, s *system.System, config util.Config) system.AWSAlarm {
				return &mockAWSAlarm{
					alarmName:          an,
					exists:             true,
					state:              "OK",
					metricName:         "CPUUtilization",
					comparisonOperator: "GreaterThanThreshold",
					threshold:          threshold,
					actionsEnabled:     true,
				}
			},
		}

		// Create resource with threshold matcher - when actual matches expected, should succeed
		alarm := &AWSAlarm{
			id:        "test-alarm",
			Exists:    true,
			Threshold: threshold,
		}

		// Validate
		results := alarm.Validate(sys)

		// Property: For any AWS CloudWatch Alarm resource with matchers,
		// validation should return results and when values match, they should succeed
		if len(results) == 0 {
			return false
		}

		// All results should succeed when actual matches expected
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
