package resource

import (
	"context"
	"testing"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// mockAWSKMS is a mock implementation of system.AWSKMS for testing
type mockAWSKMS struct {
	keyID           string
	exists          bool
	keyState        string
	keyUsage        string
	enabled         bool
	rotationEnabled bool
	err             error
}

func (m *mockAWSKMS) KeyID() string                  { return m.keyID }
func (m *mockAWSKMS) Exists() (bool, error)          { return m.exists, m.err }
func (m *mockAWSKMS) KeyState() (string, error)      { return m.keyState, m.err }
func (m *mockAWSKMS) KeyUsage() (string, error)      { return m.keyUsage, m.err }
func (m *mockAWSKMS) Enabled() (bool, error)         { return m.enabled, m.err }
func (m *mockAWSKMS) RotationEnabled() (bool, error) { return m.rotationEnabled, m.err }

func TestNewAWSKMS(t *testing.T) {
	tests := []struct {
		name    string
		mock    *mockAWSKMS
		config  util.Config
		wantErr bool
	}{
		{
			name: "successful creation with all properties",
			mock: &mockAWSKMS{
				keyID:           "test-key",
				exists:          true,
				keyState:        "Enabled",
				keyUsage:        "ENCRYPT_DECRYPT",
				enabled:         true,
				rotationEnabled: true,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "successful creation with non-existent key",
			mock: &mockAWSKMS{
				keyID:  "non-existent-key",
				exists: false,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "successful creation with ignore list",
			mock: &mockAWSKMS{
				keyID:           "test-key",
				exists:          true,
				keyState:        "Enabled",
				keyUsage:        "ENCRYPT_DECRYPT",
				enabled:         true,
				rotationEnabled: false,
			},
			config: util.Config{
				IgnoreList: []string{"key-state", "rotation-enabled"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewAWSKMS(tt.mock, tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAWSKMS() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got == nil {
				t.Error("NewAWSKMS() returned nil")
				return
			}
			if got.id != tt.mock.keyID {
				t.Errorf("NewAWSKMS() id = %v, want %v", got.id, tt.mock.keyID)
			}
		})
	}
}

func TestAWSKMS_Validate(t *testing.T) {
	tests := []struct {
		name     string
		kms      *AWSKMS
		mock     *mockAWSKMS
		wantPass bool
	}{
		{
			name: "all properties match",
			kms: &AWSKMS{
				id:              "test-key",
				Exists:          true,
				KeyState:        "Enabled",
				KeyUsage:        "ENCRYPT_DECRYPT",
				Enabled:         true,
				RotationEnabled: true,
			},
			mock: &mockAWSKMS{
				keyID:           "test-key",
				exists:          true,
				keyState:        "Enabled",
				keyUsage:        "ENCRYPT_DECRYPT",
				enabled:         true,
				rotationEnabled: true,
			},
			wantPass: true,
		},
		{
			name: "exists mismatch",
			kms: &AWSKMS{
				id:     "test-key",
				Exists: true,
			},
			mock: &mockAWSKMS{
				keyID:  "test-key",
				exists: false,
			},
			wantPass: false,
		},
		{
			name: "key state mismatch",
			kms: &AWSKMS{
				id:       "test-key",
				Exists:   true,
				KeyState: "Enabled",
			},
			mock: &mockAWSKMS{
				keyID:    "test-key",
				exists:   true,
				keyState: "Disabled",
			},
			wantPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sys := &system.System{
				NewAWSKMS: func(ctx context.Context, id string, s *system.System, config util.Config) system.AWSKMS {
					return tt.mock
				},
			}

			results := tt.kms.Validate(sys)
			if len(results) == 0 {
				t.Error("Validate() returned no results")
				return
			}

			allPassed := true
			for _, result := range results {
				if result.Result != SUCCESS {
					allPassed = false
					break
				}
			}

			if allPassed != tt.wantPass {
				t.Errorf("Validate() allPassed = %v, want %v", allPassed, tt.wantPass)
			}
		})
	}
}

func TestAWSKMS_ID(t *testing.T) {
	tests := []struct {
		name string
		kms  *AWSKMS
		want string
	}{
		{
			name: "id only",
			kms: &AWSKMS{
				id: "test-key",
			},
			want: "test-key",
		},
		{
			name: "id and KeyID same",
			kms: &AWSKMS{
				id:    "test-key",
				KeyID: "test-key",
			},
			want: "test-key",
		},
		{
			name: "id and KeyID different",
			kms: &AWSKMS{
				id:    "alias/test-key",
				KeyID: "1234abcd-12ab-34cd-56ef-1234567890ab",
			},
			want: "alias/test-key: 1234abcd-12ab-34cd-56ef-1234567890ab",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.kms.ID(); got != tt.want {
				t.Errorf("AWSKMS.ID() = %v, want %v", got, tt.want)
			}
		})
	}
}
