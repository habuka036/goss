package system

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/smithy-go"

	util2 "github.com/goss-org/goss/util"
)

// initAWSConfig initializes the AWS configuration for the System.
// It uses the AWS SDK's default credential chain and applies region/profile overrides from util.Config.
// This function is thread-safe and will only initialize once per System instance.
func (s *System) initAWSConfig(ctx context.Context, cfg util2.Config) error {
	var initErr error
	s.awsConfigOnce.Do(func() {
		// Build AWS config options
		var opts []func(*config.LoadOptions) error

		// Set region if specified
		if cfg.AWSRegion != "" {
			opts = append(opts, config.WithRegion(cfg.AWSRegion))
		}

		// Set profile if specified
		if cfg.AWSProfile != "" {
			opts = append(opts, config.WithSharedConfigProfile(cfg.AWSProfile))
		}

		// Load AWS configuration using default credential chain
		awsCfg, err := config.LoadDefaultConfig(ctx, opts...)
		if err != nil {
			initErr = fmt.Errorf("failed to load AWS configuration: %w", err)
			return
		}

		s.awsConfig = &awsCfg
	})

	return initErr
}

// GetAWSConfig returns the initialized AWS configuration.
// It will initialize the config if it hasn't been initialized yet.
func (s *System) GetAWSConfig(ctx context.Context, cfg util2.Config) (*aws.Config, error) {
	if err := s.initAWSConfig(ctx, cfg); err != nil {
		return nil, err
	}
	return s.awsConfig, nil
}

// handleAWSError processes AWS API errors and returns user-friendly error messages.
// It categorizes errors into:
// - Resource not found (returns nil - handled as validation failure)
// - Permission errors
// - Throttling errors
// - Timeout errors
// - Generic AWS errors
func handleAWSError(err error, resourceType, resourceID string) error {
	if err == nil {
		return nil
	}

	// Check for resource not found errors
	// These are treated as validation failures, not system errors
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "ResourceNotFoundException", "NoSuchEntity", "NotFound":
			// Return nil - the caller should handle this as exists=false
			return nil
		case "AccessDeniedException", "UnauthorizedOperation", "AccessDenied":
			return fmt.Errorf("[ERROR] %s: %s: Insufficient IAM permissions\nContext: %v",
				resourceType, resourceID, err)
		case "ThrottlingException", "RequestLimitExceeded", "TooManyRequestsException":
			return fmt.Errorf("[ERROR] %s: %s: AWS API rate limit exceeded\nContext: %v",
				resourceType, resourceID, err)
		}
	}

	// Check for timeout errors
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("[ERROR] %s: %s: AWS API call timed out\nContext: %v",
			resourceType, resourceID, err)
	}

	// Check for context cancellation
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("[ERROR] %s: %s: AWS API call was cancelled\nContext: %v",
			resourceType, resourceID, err)
	}

	// Generic AWS error
	return fmt.Errorf("[ERROR] %s: %s: AWS API error\nContext: %v",
		resourceType, resourceID, err)
}
