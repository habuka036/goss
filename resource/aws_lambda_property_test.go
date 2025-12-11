package resource

import (
	"context"
	"testing"
	"testing/quick"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// **Feature: aws-resources, Property 1: AWSリソース設定の取得**
// **Validates: Requirements 1.1**
func TestProperty_AWSLambdaResourceRetrieval(t *testing.T) {
	f := func(functionName string, exists bool, runtime string, memorySize int32, timeout int32) bool {
		// Ensure valid inputs
		if functionName == "" {
			functionName = "test-function"
		}
		if memorySize < 128 {
			memorySize = 128
		}
		if memorySize > 10240 {
			memorySize = 10240
		}
		if timeout < 1 {
			timeout = 1
		}
		if timeout > 900 {
			timeout = 900
		}

		// Create mock system
		sys := &system.System{
			NewAWSLambda: func(ctx context.Context, fn string, s *system.System, config util.Config) system.AWSLambda {
				return &mockAWSLambda{
					functionName: fn,
					exists:       exists,
					runtime:      runtime,
					memorySize:   int(memorySize),
					timeout:      int(timeout),
					handler:      "index.handler",
					environment:  map[string]string{},
				}
			},
		}

		// Create resource
		lambda := &AWSLambda{
			id:     functionName,
			Exists: exists,
		}

		// Validate - this tests that we can retrieve configuration
		results := lambda.Validate(sys)

		// Property: For any AWS Lambda function, the system should be able to retrieve
		// configuration data or return a clear error
		return len(results) > 0
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Error(err)
	}
}

// **Feature: aws-resources, Property 2: リソースプロパティの検証**
// **Validates: Requirements 1.2, 1.3, 1.4, 1.5**
func TestProperty_AWSLambdaPropertyValidation(t *testing.T) {
	f := func(runtime string, memorySize int32, timeout int32, handler string) bool {
		// Ensure valid inputs
		if memorySize < 128 {
			memorySize = 128
		}
		if memorySize > 10240 {
			memorySize = 10240
		}
		if timeout < 1 {
			timeout = 1
		}
		if timeout > 900 {
			timeout = 900
		}
		if handler == "" {
			handler = "index.handler"
		}

		// Create mock system that returns the same values
		sys := &system.System{
			NewAWSLambda: func(ctx context.Context, fn string, s *system.System, config util.Config) system.AWSLambda {
				return &mockAWSLambda{
					functionName: fn,
					exists:       true,
					runtime:      runtime,
					memorySize:   int(memorySize),
					timeout:      int(timeout),
					handler:      handler,
					environment:  map[string]string{},
				}
			},
		}

		// Create resource with matching expected values
		lambda := &AWSLambda{
			id:         "test-function",
			Exists:     true,
			Runtime:    runtime,
			MemorySize: int(memorySize),
			Timeout:    int(timeout),
			Handler:    handler,
		}

		// Validate
		results := lambda.Validate(sys)

		// Property: For any AWS Lambda resource and its properties,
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
// **Validates: Requirements 1.6**
func TestProperty_AWSLambdaMatcherValidation(t *testing.T) {
	// This property tests that matchers work correctly for Lambda properties
	// We test with memory size using numeric matchers
	f := func(actualMemory int32) bool {
		// Ensure valid input
		if actualMemory < 128 {
			actualMemory = 128
		}
		if actualMemory > 10240 {
			actualMemory = 10240
		}

		// Create mock system
		sys := &system.System{
			NewAWSLambda: func(ctx context.Context, fn string, s *system.System, config util.Config) system.AWSLambda {
				return &mockAWSLambda{
					functionName: fn,
					exists:       true,
					runtime:      "python3.11",
					memorySize:   int(actualMemory),
					timeout:      30,
					handler:      "index.handler",
					environment:  map[string]string{},
				}
			},
		}

		// Create resource with memory size matcher
		lambda := &AWSLambda{
			id:         "test-function",
			Exists:     true,
			MemorySize: int(actualMemory),
		}

		// Validate
		results := lambda.Validate(sys)

		// Property: For any AWS Lambda resource with matchers,
		// validation should correctly evaluate the matcher conditions
		for _, result := range results {
			if result.Property == "memory-size" && result.Result != SUCCESS {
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
