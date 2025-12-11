package resource

import (
	"context"
	"testing"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// mockAWSLambda is a mock implementation of system.AWSLambda for testing
type mockAWSLambda struct {
	functionName string
	exists       bool
	runtime      string
	memorySize   int
	timeout      int
	handler      string
	environment  map[string]string
	err          error
}

func (m *mockAWSLambda) FunctionName() string                    { return m.functionName }
func (m *mockAWSLambda) Exists() (bool, error)                   { return m.exists, m.err }
func (m *mockAWSLambda) Runtime() (string, error)                { return m.runtime, m.err }
func (m *mockAWSLambda) MemorySize() (int, error)                { return m.memorySize, m.err }
func (m *mockAWSLambda) Timeout() (int, error)                   { return m.timeout, m.err }
func (m *mockAWSLambda) Handler() (string, error)                { return m.handler, m.err }
func (m *mockAWSLambda) Environment() (map[string]string, error) { return m.environment, m.err }

func TestNewAWSLambda(t *testing.T) {
	tests := []struct {
		name    string
		mock    *mockAWSLambda
		config  util.Config
		wantErr bool
	}{
		{
			name: "successful creation with all properties",
			mock: &mockAWSLambda{
				functionName: "test-function",
				exists:       true,
				runtime:      "python3.11",
				memorySize:   512,
				timeout:      30,
				handler:      "index.handler",
				environment: map[string]string{
					"ENV": "production",
				},
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "function does not exist",
			mock: &mockAWSLambda{
				functionName: "nonexistent-function",
				exists:       false,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "with ignore list",
			mock: &mockAWSLambda{
				functionName: "test-function",
				exists:       true,
				runtime:      "python3.11",
				memorySize:   512,
			},
			config: util.Config{
				IgnoreList: []string{"runtime", "memory-size"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lambda, err := NewAWSLambda(tt.mock, tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAWSLambda() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}

			if lambda.id != tt.mock.functionName {
				t.Errorf("NewAWSLambda() id = %v, want %v", lambda.id, tt.mock.functionName)
			}

			if lambda.Exists != tt.mock.exists {
				t.Errorf("NewAWSLambda() Exists = %v, want %v", lambda.Exists, tt.mock.exists)
			}

			// Check that ignored properties are not set
			if contains(tt.config.IgnoreList, "runtime") && lambda.Runtime != nil {
				t.Errorf("NewAWSLambda() Runtime should be nil when in ignore list")
			}
			if contains(tt.config.IgnoreList, "memory-size") && lambda.MemorySize != nil {
				t.Errorf("NewAWSLambda() MemorySize should be nil when in ignore list")
			}
		})
	}
}

func TestAWSLambdaID(t *testing.T) {
	tests := []struct {
		name       string
		lambda     *AWSLambda
		expectedID string
	}{
		{
			name: "ID with function name",
			lambda: &AWSLambda{
				id:           "my-function",
				FunctionName: "my-function-name",
			},
			expectedID: "my-function: my-function-name",
		},
		{
			name: "ID without function name",
			lambda: &AWSLambda{
				id: "my-function",
			},
			expectedID: "my-function",
		},
		{
			name: "ID when function name equals id",
			lambda: &AWSLambda{
				id:           "my-function",
				FunctionName: "my-function",
			},
			expectedID: "my-function",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.lambda.ID(); got != tt.expectedID {
				t.Errorf("AWSLambda.ID() = %v, want %v", got, tt.expectedID)
			}
		})
	}
}

func TestAWSLambdaResourceMethods(t *testing.T) {
	lambda := &AWSLambda{
		id:    "test-function",
		Title: "Test Lambda",
		Meta:  meta{"key": "value"},
	}

	if lambda.TypeKey() != AWSLambdaResourceKey {
		t.Errorf("TypeKey() = %v, want %v", lambda.TypeKey(), AWSLambdaResourceKey)
	}

	if lambda.TypeName() != AWSLambdaResourceName {
		t.Errorf("TypeName() = %v, want %v", lambda.TypeName(), AWSLambdaResourceName)
	}

	if lambda.GetTitle() != "Test Lambda" {
		t.Errorf("GetTitle() = %v, want %v", lambda.GetTitle(), "Test Lambda")
	}

	if lambda.GetMeta()["key"] != "value" {
		t.Errorf("GetMeta() = %v, want %v", lambda.GetMeta(), meta{"key": "value"})
	}

	lambda.SetID("new-id")
	if lambda.id != "new-id" {
		t.Errorf("SetID() failed, id = %v, want %v", lambda.id, "new-id")
	}

	lambda.SetSkip()
	if !lambda.Skip {
		t.Errorf("SetSkip() failed, Skip = %v, want true", lambda.Skip)
	}
}

func TestAWSLambdaGetFunctionName(t *testing.T) {
	tests := []struct {
		name     string
		lambda   *AWSLambda
		expected string
	}{
		{
			name: "with function name set",
			lambda: &AWSLambda{
				id:           "test-id",
				FunctionName: "my-function",
			},
			expected: "my-function",
		},
		{
			name: "without function name",
			lambda: &AWSLambda{
				id: "test-id",
			},
			expected: "test-id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.lambda.GetFunctionName(); got != tt.expected {
				t.Errorf("GetFunctionName() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAWSLambdaValidate(t *testing.T) {
	// Create a mock system
	sys := &system.System{
		NewAWSLambda: func(ctx context.Context, functionName string, s *system.System, config util.Config) system.AWSLambda {
			return &mockAWSLambda{
				functionName: functionName,
				exists:       true,
				runtime:      "python3.11",
				memorySize:   512,
				timeout:      30,
				handler:      "index.handler",
				environment: map[string]string{
					"ENV": "production",
				},
			}
		},
	}

	lambda := &AWSLambda{
		id:          "test-function",
		Exists:      true,
		Runtime:     "python3.11",
		MemorySize:  512,
		Timeout:     30,
		Handler:     "index.handler",
		Environment: map[string]string{"ENV": "production"},
	}

	results := lambda.Validate(sys)

	if len(results) == 0 {
		t.Error("Validate() returned no results")
	}

	// Check that exists was validated
	foundExists := false
	for _, result := range results {
		if result.Property == "exists" {
			foundExists = true
			break
		}
	}
	if !foundExists {
		t.Error("Validate() did not validate 'exists' property")
	}
}
