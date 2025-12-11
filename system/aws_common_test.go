package system

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/smithy-go"
	util2 "github.com/goss-org/goss/util"
)

// TestInitAWSConfig tests the AWS configuration initialization
func TestInitAWSConfig(t *testing.T) {
	tests := []struct {
		name      string
		config    util2.Config
		wantError bool
	}{
		{
			name: "default configuration",
			config: util2.Config{
				AWSRegion:  "",
				AWSProfile: "",
			},
			wantError: false,
		},
		{
			name: "with region specified",
			config: util2.Config{
				AWSRegion:  "us-west-2",
				AWSProfile: "",
			},
			wantError: false,
		},
		{
			name: "with non-existent profile specified",
			config: util2.Config{
				AWSRegion:  "",
				AWSProfile: "test-profile-does-not-exist",
			},
			wantError: true, // Profile doesn't exist, so we expect an error
		},
		{
			name: "with both region and non-existent profile",
			config: util2.Config{
				AWSRegion:  "eu-west-1",
				AWSProfile: "test-profile-does-not-exist",
			},
			wantError: true, // Profile doesn't exist, so we expect an error
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sys := &System{}
			ctx := context.Background()

			err := sys.initAWSConfig(ctx, tt.config)

			if tt.wantError && err == nil {
				t.Errorf("initAWSConfig() expected error but got none")
			}
			if !tt.wantError && err != nil {
				t.Errorf("initAWSConfig() unexpected error: %v", err)
			}

			// Verify config was initialized
			if !tt.wantError && sys.awsConfig == nil {
				t.Errorf("initAWSConfig() awsConfig is nil")
			}

			// Verify region is set correctly if specified
			if !tt.wantError && tt.config.AWSRegion != "" && sys.awsConfig != nil {
				if sys.awsConfig.Region != tt.config.AWSRegion {
					t.Errorf("initAWSConfig() region = %v, want %v", sys.awsConfig.Region, tt.config.AWSRegion)
				}
			}
		})
	}
}

// TestInitAWSConfigOnce tests that AWS config is only initialized once
func TestInitAWSConfigOnce(t *testing.T) {
	sys := &System{}
	ctx := context.Background()
	config := util2.Config{
		AWSRegion: "us-east-1",
	}

	// Initialize first time
	err := sys.initAWSConfig(ctx, config)
	if err != nil {
		t.Fatalf("initAWSConfig() first call failed: %v", err)
	}

	firstConfig := sys.awsConfig

	// Try to initialize again with different region
	config.AWSRegion = "us-west-2"
	err = sys.initAWSConfig(ctx, config)
	if err != nil {
		t.Fatalf("initAWSConfig() second call failed: %v", err)
	}

	// Config should be the same (not re-initialized)
	if sys.awsConfig != firstConfig {
		t.Errorf("initAWSConfig() was called twice, expected single initialization")
	}

	// Region should still be the first one
	if sys.awsConfig.Region != "us-east-1" {
		t.Errorf("initAWSConfig() region changed on second call, expected us-east-1, got %v", sys.awsConfig.Region)
	}
}

// TestGetAWSConfig tests the GetAWSConfig method
func TestGetAWSConfig(t *testing.T) {
	sys := &System{}
	ctx := context.Background()
	config := util2.Config{
		AWSRegion: "ap-southeast-1",
	}

	awsConfig, err := sys.GetAWSConfig(ctx, config)
	if err != nil {
		t.Fatalf("GetAWSConfig() failed: %v", err)
	}

	if awsConfig == nil {
		t.Errorf("GetAWSConfig() returned nil config")
	}

	if awsConfig.Region != "ap-southeast-1" {
		t.Errorf("GetAWSConfig() region = %v, want ap-southeast-1", awsConfig.Region)
	}
}

// mockAPIError is a mock implementation of smithy.APIError for testing
type mockAPIError struct {
	code    string
	message string
}

func (m *mockAPIError) Error() string {
	return m.message
}

func (m *mockAPIError) ErrorCode() string {
	return m.code
}

func (m *mockAPIError) ErrorMessage() string {
	return m.message
}

func (m *mockAPIError) ErrorFault() smithy.ErrorFault {
	return smithy.FaultUnknown
}

// TestHandleAWSError tests the error handling function
func TestHandleAWSError(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		resourceType string
		resourceID   string
		wantNil      bool
		wantContains string
	}{
		{
			name:         "nil error",
			err:          nil,
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      true,
		},
		{
			name:         "ResourceNotFoundException",
			err:          &mockAPIError{code: "ResourceNotFoundException", message: "not found"},
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      true, // Resource not found is treated as validation failure
		},
		{
			name:         "NoSuchEntity",
			err:          &mockAPIError{code: "NoSuchEntity", message: "entity not found"},
			resourceType: "AWSKMS",
			resourceID:   "test-key",
			wantNil:      true,
		},
		{
			name:         "NotFound",
			err:          &mockAPIError{code: "NotFound", message: "not found"},
			resourceType: "AWSECR",
			resourceID:   "test-repo",
			wantNil:      true,
		},
		{
			name:         "AccessDeniedException",
			err:          &mockAPIError{code: "AccessDeniedException", message: "access denied"},
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      false,
			wantContains: "Insufficient IAM permissions",
		},
		{
			name:         "UnauthorizedOperation",
			err:          &mockAPIError{code: "UnauthorizedOperation", message: "unauthorized"},
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      false,
			wantContains: "Insufficient IAM permissions",
		},
		{
			name:         "ThrottlingException",
			err:          &mockAPIError{code: "ThrottlingException", message: "throttled"},
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      false,
			wantContains: "rate limit exceeded",
		},
		{
			name:         "RequestLimitExceeded",
			err:          &mockAPIError{code: "RequestLimitExceeded", message: "limit exceeded"},
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      false,
			wantContains: "rate limit exceeded",
		},
		{
			name:         "context deadline exceeded",
			err:          context.DeadlineExceeded,
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      false,
			wantContains: "timed out",
		},
		{
			name:         "context canceled",
			err:          context.Canceled,
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      false,
			wantContains: "cancelled",
		},
		{
			name:         "generic error",
			err:          errors.New("some generic error"),
			resourceType: "AWSLambda",
			resourceID:   "test-function",
			wantNil:      false,
			wantContains: "AWS API error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handleAWSError(tt.err, tt.resourceType, tt.resourceID)

			if tt.wantNil {
				if result != nil {
					t.Errorf("handleAWSError() = %v, want nil", result)
				}
			} else {
				if result == nil {
					t.Errorf("handleAWSError() = nil, want error")
				} else if tt.wantContains != "" {
					errMsg := result.Error()
					if !contains(errMsg, tt.wantContains) {
						t.Errorf("handleAWSError() error = %v, want to contain %v", errMsg, tt.wantContains)
					}
					// Verify error message includes resource type and ID
					if !contains(errMsg, tt.resourceType) {
						t.Errorf("handleAWSError() error = %v, want to contain resource type %v", errMsg, tt.resourceType)
					}
					if !contains(errMsg, tt.resourceID) {
						t.Errorf("handleAWSError() error = %v, want to contain resource ID %v", errMsg, tt.resourceID)
					}
				}
			}
		})
	}
}

// contains checks if a string contains a substring (case-insensitive helper)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
