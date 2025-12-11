package resource

import (
	"context"
	"testing"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// mockAWSAlarm is a mock implementation of system.AWSAlarm for testing
type mockAWSAlarm struct {
	alarmName          string
	exists             bool
	state              string
	metricName         string
	comparisonOperator string
	threshold          float64
	actionsEnabled     bool
	err                error
}

func (m *mockAWSAlarm) AlarmName() string                   { return m.alarmName }
func (m *mockAWSAlarm) Exists() (bool, error)               { return m.exists, m.err }
func (m *mockAWSAlarm) State() (string, error)              { return m.state, m.err }
func (m *mockAWSAlarm) MetricName() (string, error)         { return m.metricName, m.err }
func (m *mockAWSAlarm) ComparisonOperator() (string, error) { return m.comparisonOperator, m.err }
func (m *mockAWSAlarm) Threshold() (float64, error)         { return m.threshold, m.err }
func (m *mockAWSAlarm) ActionsEnabled() (bool, error)       { return m.actionsEnabled, m.err }

func TestNewAWSAlarm(t *testing.T) {
	tests := []struct {
		name    string
		mock    *mockAWSAlarm
		config  util.Config
		wantErr bool
	}{
		{
			name: "successful creation with all properties",
			mock: &mockAWSAlarm{
				alarmName:          "test-alarm",
				exists:             true,
				state:              "OK",
				metricName:         "CPUUtilization",
				comparisonOperator: "GreaterThanThreshold",
				threshold:          80.0,
				actionsEnabled:     true,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "alarm does not exist",
			mock: &mockAWSAlarm{
				alarmName: "nonexistent-alarm",
				exists:    false,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "with ignore list",
			mock: &mockAWSAlarm{
				alarmName:  "test-alarm",
				exists:     true,
				state:      "OK",
				metricName: "CPUUtilization",
			},
			config: util.Config{
				IgnoreList: []string{"state", "metric-name"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alarm, err := NewAWSAlarm(tt.mock, tt.config)

			if (err != nil) != tt.wantErr {
				t.Errorf("NewAWSAlarm() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err == nil {
				if alarm.id != tt.mock.alarmName {
					t.Errorf("NewAWSAlarm() id = %v, want %v", alarm.id, tt.mock.alarmName)
				}

				if alarm.Exists != tt.mock.exists {
					t.Errorf("NewAWSAlarm() Exists = %v, want %v", alarm.Exists, tt.mock.exists)
				}

				// Check that ignored properties are not set
				if contains(tt.config.IgnoreList, "state") && alarm.State != nil {
					t.Errorf("NewAWSAlarm() State should be nil when in ignore list")
				}
			}
		})
	}
}

func TestAWSAlarm_ID(t *testing.T) {
	tests := []struct {
		name       string
		alarm      *AWSAlarm
		expectedID string
	}{
		{
			name: "ID with alarm name different from id",
			alarm: &AWSAlarm{
				id:        "alarm-1",
				AlarmName: "my-alarm",
			},
			expectedID: "alarm-1: my-alarm",
		},
		{
			name: "ID with alarm name same as id",
			alarm: &AWSAlarm{
				id:        "my-alarm",
				AlarmName: "my-alarm",
			},
			expectedID: "my-alarm",
		},
		{
			name: "ID with no alarm name",
			alarm: &AWSAlarm{
				id: "alarm-1",
			},
			expectedID: "alarm-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.alarm.ID(); got != tt.expectedID {
				t.Errorf("AWSAlarm.ID() = %v, want %v", got, tt.expectedID)
			}
		})
	}
}

func TestAWSAlarm_GetAlarmName(t *testing.T) {
	tests := []struct {
		name     string
		alarm    *AWSAlarm
		expected string
	}{
		{
			name: "returns AlarmName when set",
			alarm: &AWSAlarm{
				id:        "alarm-1",
				AlarmName: "my-alarm",
			},
			expected: "my-alarm",
		},
		{
			name: "returns id when AlarmName is empty",
			alarm: &AWSAlarm{
				id: "alarm-1",
			},
			expected: "alarm-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.alarm.GetAlarmName(); got != tt.expected {
				t.Errorf("AWSAlarm.GetAlarmName() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAWSAlarm_Validate(t *testing.T) {
	// Test that Validate returns results
	mock := &mockAWSAlarm{
		alarmName:          "test-alarm",
		exists:             true,
		state:              "OK",
		metricName:         "CPUUtilization",
		comparisonOperator: "GreaterThanThreshold",
		threshold:          80.0,
		actionsEnabled:     true,
	}

	sys := &system.System{
		NewAWSAlarm: func(ctx context.Context, an string, s *system.System, config util.Config) system.AWSAlarm {
			return mock
		},
	}

	alarm := &AWSAlarm{
		id:     "test-alarm",
		Exists: true,
	}

	results := alarm.Validate(sys)

	if len(results) == 0 {
		t.Error("Validate() returned no results")
	}
}

func TestAWSAlarm_TypeKey(t *testing.T) {
	alarm := &AWSAlarm{}
	if got := alarm.TypeKey(); got != AWSAlarmResourceKey {
		t.Errorf("AWSAlarm.TypeKey() = %v, want %v", got, AWSAlarmResourceKey)
	}
}

func TestAWSAlarm_TypeName(t *testing.T) {
	alarm := &AWSAlarm{}
	if got := alarm.TypeName(); got != AWSAlarmResourceName {
		t.Errorf("AWSAlarm.TypeName() = %v, want %v", got, AWSAlarmResourceName)
	}
}
