package resource

import (
	"context"
	"testing"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// mockAWSEventBridge is a mock implementation of system.AWSEventBridge for testing
type mockAWSEventBridge struct {
	ruleName           string
	exists             bool
	enabled            bool
	state              string
	eventPattern       string
	scheduleExpression string
	err                error
}

func (m *mockAWSEventBridge) RuleName() string                    { return m.ruleName }
func (m *mockAWSEventBridge) Exists() (bool, error)               { return m.exists, m.err }
func (m *mockAWSEventBridge) Enabled() (bool, error)              { return m.enabled, m.err }
func (m *mockAWSEventBridge) State() (string, error)              { return m.state, m.err }
func (m *mockAWSEventBridge) EventPattern() (string, error)       { return m.eventPattern, m.err }
func (m *mockAWSEventBridge) ScheduleExpression() (string, error) { return m.scheduleExpression, m.err }

func TestNewAWSEventBridge(t *testing.T) {
	tests := []struct {
		name    string
		mock    *mockAWSEventBridge
		config  util.Config
		wantErr bool
	}{
		{
			name: "successful creation with all properties",
			mock: &mockAWSEventBridge{
				ruleName:           "test-rule",
				exists:             true,
				enabled:            true,
				state:              "ENABLED",
				eventPattern:       `{"source":["aws.ec2"]}`,
				scheduleExpression: "",
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "rule with schedule expression",
			mock: &mockAWSEventBridge{
				ruleName:           "scheduled-rule",
				exists:             true,
				enabled:            true,
				state:              "ENABLED",
				eventPattern:       "",
				scheduleExpression: "rate(5 minutes)",
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "rule does not exist",
			mock: &mockAWSEventBridge{
				ruleName: "nonexistent-rule",
				exists:   false,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "with ignore list",
			mock: &mockAWSEventBridge{
				ruleName:     "test-rule",
				exists:       true,
				enabled:      true,
				state:        "ENABLED",
				eventPattern: `{"source":["aws.ec2"]}`,
			},
			config: util.Config{
				IgnoreList: []string{"enabled", "event-pattern"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eventBridge, err := NewAWSEventBridge(tt.mock, tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAWSEventBridge() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}

			if eventBridge.id != tt.mock.ruleName {
				t.Errorf("NewAWSEventBridge() id = %v, want %v", eventBridge.id, tt.mock.ruleName)
			}

			if eventBridge.Exists != tt.mock.exists {
				t.Errorf("NewAWSEventBridge() Exists = %v, want %v", eventBridge.Exists, tt.mock.exists)
			}

			// Check that ignored properties are not set
			if contains(tt.config.IgnoreList, "enabled") && eventBridge.Enabled != nil {
				t.Errorf("NewAWSEventBridge() Enabled should be nil when in ignore list")
			}
			if contains(tt.config.IgnoreList, "event-pattern") && eventBridge.EventPattern != nil {
				t.Errorf("NewAWSEventBridge() EventPattern should be nil when in ignore list")
			}
		})
	}
}

func TestAWSEventBridgeID(t *testing.T) {
	tests := []struct {
		name        string
		eventBridge *AWSEventBridge
		expectedID  string
	}{
		{
			name: "ID with rule name",
			eventBridge: &AWSEventBridge{
				id:       "my-rule",
				RuleName: "my-rule-name",
			},
			expectedID: "my-rule: my-rule-name",
		},
		{
			name: "ID without rule name",
			eventBridge: &AWSEventBridge{
				id: "my-rule",
			},
			expectedID: "my-rule",
		},
		{
			name: "ID when rule name equals id",
			eventBridge: &AWSEventBridge{
				id:       "my-rule",
				RuleName: "my-rule",
			},
			expectedID: "my-rule",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.eventBridge.ID(); got != tt.expectedID {
				t.Errorf("AWSEventBridge.ID() = %v, want %v", got, tt.expectedID)
			}
		})
	}
}

func TestAWSEventBridgeResourceMethods(t *testing.T) {
	eventBridge := &AWSEventBridge{
		id:    "test-rule",
		Title: "Test EventBridge Rule",
		Meta:  meta{"key": "value"},
	}

	if eventBridge.TypeKey() != AWSEventBridgeResourceKey {
		t.Errorf("TypeKey() = %v, want %v", eventBridge.TypeKey(), AWSEventBridgeResourceKey)
	}

	if eventBridge.TypeName() != AWSEventBridgeResourceName {
		t.Errorf("TypeName() = %v, want %v", eventBridge.TypeName(), AWSEventBridgeResourceName)
	}

	if eventBridge.GetTitle() != "Test EventBridge Rule" {
		t.Errorf("GetTitle() = %v, want %v", eventBridge.GetTitle(), "Test EventBridge Rule")
	}

	if eventBridge.GetMeta()["key"] != "value" {
		t.Errorf("GetMeta() = %v, want %v", eventBridge.GetMeta(), meta{"key": "value"})
	}

	eventBridge.SetID("new-id")
	if eventBridge.id != "new-id" {
		t.Errorf("SetID() failed, id = %v, want %v", eventBridge.id, "new-id")
	}

	eventBridge.SetSkip()
	if !eventBridge.Skip {
		t.Errorf("SetSkip() failed, Skip = %v, want true", eventBridge.Skip)
	}
}

func TestAWSEventBridgeGetRuleName(t *testing.T) {
	tests := []struct {
		name        string
		eventBridge *AWSEventBridge
		expected    string
	}{
		{
			name: "with rule name set",
			eventBridge: &AWSEventBridge{
				id:       "test-id",
				RuleName: "my-rule",
			},
			expected: "my-rule",
		},
		{
			name: "without rule name",
			eventBridge: &AWSEventBridge{
				id: "test-id",
			},
			expected: "test-id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.eventBridge.GetRuleName(); got != tt.expected {
				t.Errorf("GetRuleName() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAWSEventBridgeValidate(t *testing.T) {
	// Create a mock system
	sys := &system.System{
		NewAWSEventBridge: func(ctx context.Context, ruleName string, s *system.System, config util.Config) system.AWSEventBridge {
			return &mockAWSEventBridge{
				ruleName:           ruleName,
				exists:             true,
				enabled:            true,
				state:              "ENABLED",
				eventPattern:       `{"source":["aws.ec2"]}`,
				scheduleExpression: "",
			}
		},
	}

	eventBridge := &AWSEventBridge{
		id:           "test-rule",
		Exists:       true,
		Enabled:      true,
		State:        "ENABLED",
		EventPattern: `{"source":["aws.ec2"]}`,
	}

	results := eventBridge.Validate(sys)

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
