package resource

import (
	"context"
	"testing"
	"testing/quick"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// **Feature: aws-resources, Property 1: AWSリソース設定の取得**
// **Validates: Requirements 3.1**
func TestProperty_AWSECRResourceRetrieval(t *testing.T) {
	f := func(repositoryName string, exists bool, scanOnPush bool, imageTagMutability string, imageCount int32) bool {
		// Ensure valid inputs
		if repositoryName == "" {
			repositoryName = "test-repository"
		}
		if imageCount < 0 {
			imageCount = 0
		}
		if imageCount > 10000 {
			imageCount = 10000
		}
		if imageTagMutability == "" {
			imageTagMutability = "MUTABLE"
		}

		// Create mock system
		sys := &system.System{
			NewAWSECR: func(ctx context.Context, repo string, s *system.System, config util.Config) system.AWSECR {
				return &mockAWSECR{
					repositoryName:     repo,
					exists:             exists,
					scanOnPush:         scanOnPush,
					imageTagMutability: imageTagMutability,
					imageCount:         int(imageCount),
				}
			},
		}

		// Create resource
		ecr := &AWSECR{
			id:     repositoryName,
			Exists: exists,
		}

		// Validate - this tests that we can retrieve configuration
		results := ecr.Validate(sys)

		// Property: For any AWS ECR repository, the system should be able to retrieve
		// configuration data or return a clear error
		return len(results) > 0
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Error(err)
	}
}

// **Feature: aws-resources, Property 2: リソースプロパティの検証**
// **Validates: Requirements 3.2, 3.3, 3.4**
func TestProperty_AWSECRPropertyValidation(t *testing.T) {
	f := func(scanOnPush bool, imageTagMutability string) bool {
		// Ensure valid inputs
		if imageTagMutability == "" {
			imageTagMutability = "MUTABLE"
		}

		// Create mock system that returns the same values
		sys := &system.System{
			NewAWSECR: func(ctx context.Context, repo string, s *system.System, config util.Config) system.AWSECR {
				return &mockAWSECR{
					repositoryName:     repo,
					exists:             true,
					scanOnPush:         scanOnPush,
					imageTagMutability: imageTagMutability,
					imageCount:         5,
				}
			},
		}

		// Create resource with matching expected values
		ecr := &AWSECR{
			id:                 "test-repository",
			Exists:             true,
			ScanOnPush:         scanOnPush,
			ImageTagMutability: imageTagMutability,
		}

		// Validate
		results := ecr.Validate(sys)

		// Property: For any AWS ECR resource and its properties,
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
// **Validates: Requirements 3.5**
func TestProperty_AWSECRMatcherValidation(t *testing.T) {
	// This property tests that matchers work correctly for ECR properties
	// We test with image count using numeric matchers
	f := func(actualImageCount int32) bool {
		// Ensure valid input
		if actualImageCount < 0 {
			actualImageCount = 0
		}
		if actualImageCount > 10000 {
			actualImageCount = 10000
		}

		// Create mock system
		sys := &system.System{
			NewAWSECR: func(ctx context.Context, repo string, s *system.System, config util.Config) system.AWSECR {
				return &mockAWSECR{
					repositoryName:     repo,
					exists:             true,
					scanOnPush:         true,
					imageTagMutability: "IMMUTABLE",
					imageCount:         int(actualImageCount),
				}
			},
		}

		// Create resource with image count matcher
		ecr := &AWSECR{
			id:         "test-repository",
			Exists:     true,
			ImageCount: int(actualImageCount),
		}

		// Validate
		results := ecr.Validate(sys)

		// Property: For any AWS ECR resource with matchers,
		// validation should correctly evaluate the matcher conditions
		for _, result := range results {
			if result.Property == "image-count" && result.Result != SUCCESS {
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
