package resource

import (
	"context"
	"testing"
	"testing/quick"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// **Feature: aws-resources, Property 1: AWSリソース設定の取得**
// **Validates: Requirements 2.1**
func TestProperty_AWSKMSResourceRetrieval(t *testing.T) {
	f := func(keyID string, exists bool, keyState string, keyUsage string) bool {
		// Ensure valid inputs
		if keyID == "" {
			keyID = "test-key"
		}

		// Create mock system
		sys := &system.System{
			NewAWSKMS: func(ctx context.Context, id string, s *system.System, config util.Config) system.AWSKMS {
				return &mockAWSKMS{
					keyID:           id,
					exists:          exists,
					keyState:        keyState,
					keyUsage:        keyUsage,
					enabled:         true,
					rotationEnabled: false,
				}
			},
		}

		// Create resource
		kms := &AWSKMS{
			id:     keyID,
			Exists: exists,
		}

		// Validate - this tests that we can retrieve configuration
		results := kms.Validate(sys)

		// Property: For any AWS KMS key, the system should be able to retrieve
		// configuration data or return a clear error
		return len(results) > 0
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Error(err)
	}
}

// **Feature: aws-resources, Property 2: リソースプロパティの検証**
// **Validates: Requirements 2.2, 2.3, 2.4, 2.5**
func TestProperty_AWSKMSPropertyValidation(t *testing.T) {
	f := func(keyState string, keyUsage string, enabled bool, rotationEnabled bool) bool {
		// Ensure valid inputs
		if keyState == "" {
			keyState = "Enabled"
		}
		if keyUsage == "" {
			keyUsage = "ENCRYPT_DECRYPT"
		}

		// Create mock system that returns the same values
		sys := &system.System{
			NewAWSKMS: func(ctx context.Context, id string, s *system.System, config util.Config) system.AWSKMS {
				return &mockAWSKMS{
					keyID:           id,
					exists:          true,
					keyState:        keyState,
					keyUsage:        keyUsage,
					enabled:         enabled,
					rotationEnabled: rotationEnabled,
				}
			},
		}

		// Create resource with matching expected values
		kms := &AWSKMS{
			id:              "test-key",
			Exists:          true,
			KeyState:        keyState,
			KeyUsage:        keyUsage,
			Enabled:         enabled,
			RotationEnabled: rotationEnabled,
		}

		// Validate
		results := kms.Validate(sys)

		// Property: For any AWS KMS resource and its properties,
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
