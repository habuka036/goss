package resource

import (
	"context"
	"testing"
	"testing/quick"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// mockAWSChatbot is a mock implementation of system.AWSChatbot for testing
type mockAWSChatbot struct {
	configurationArn  string
	exists            bool
	configurationName string
	iamRoleArn        string
	snsTopicArns      []string
	err               error
}

func (m *mockAWSChatbot) ConfigurationArn() string           { return m.configurationArn }
func (m *mockAWSChatbot) Exists() (bool, error)              { return m.exists, m.err }
func (m *mockAWSChatbot) ConfigurationName() (string, error) { return m.configurationName, m.err }
func (m *mockAWSChatbot) IamRoleArn() (string, error)        { return m.iamRoleArn, m.err }
func (m *mockAWSChatbot) SnsTopicArns() ([]string, error)    { return m.snsTopicArns, m.err }

// **Feature: aws-resources, Property 1: AWSリソース設定の取得**
// **Validates: Requirements 6.1**
func TestProperty_AWSChatbotResourceRetrieval(t *testing.T) {
	f := func(configurationArn string, exists bool, configurationName string, iamRoleArn string) bool {
		// Ensure valid inputs
		if configurationArn == "" {
			configurationArn = "arn:aws:chatbot::123456789012:chat-configuration/slack/test-config"
		}
		if configurationName == "" {
			configurationName = "test-config"
		}
		if iamRoleArn == "" {
			iamRoleArn = "arn:aws:iam::123456789012:role/ChatbotRole"
		}

		// Create mock system
		sys := &system.System{
			NewAWSChatbot: func(ctx context.Context, arn string, s *system.System, config util.Config) system.AWSChatbot {
				return &mockAWSChatbot{
					configurationArn:  arn,
					exists:            exists,
					configurationName: configurationName,
					iamRoleArn:        iamRoleArn,
					snsTopicArns:      []string{},
				}
			},
		}

		// Create resource
		chatbot := &AWSChatbot{
			id:     configurationArn,
			Exists: exists,
		}

		// Validate - this tests that we can retrieve configuration
		results := chatbot.Validate(sys)

		// Property: For any AWS Chatbot configuration, the system should be able to retrieve
		// configuration data or return a clear error
		return len(results) > 0
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Error(err)
	}
}

// **Feature: aws-resources, Property 2: リソースプロパティの検証**
// **Validates: Requirements 6.2, 6.3**
func TestProperty_AWSChatbotPropertyValidation(t *testing.T) {
	f := func(configurationName string, iamRoleArn string) bool {
		// Ensure valid inputs
		if configurationName == "" {
			configurationName = "test-config"
		}
		if iamRoleArn == "" {
			iamRoleArn = "arn:aws:iam::123456789012:role/ChatbotRole"
		}

		configurationArn := "arn:aws:chatbot::123456789012:chat-configuration/slack/test-config"

		// Create mock system that returns the same values
		sys := &system.System{
			NewAWSChatbot: func(ctx context.Context, arn string, s *system.System, config util.Config) system.AWSChatbot {
				return &mockAWSChatbot{
					configurationArn:  arn,
					exists:            true,
					configurationName: configurationName,
					iamRoleArn:        iamRoleArn,
					snsTopicArns:      []string{},
				}
			},
		}

		// Create resource with matching expected values
		chatbot := &AWSChatbot{
			id:                configurationArn,
			Exists:            true,
			ConfigurationName: configurationName,
			IamRoleArn:        iamRoleArn,
		}

		// Validate
		results := chatbot.Validate(sys)

		// Property: For any AWS Chatbot resource and its properties,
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
// **Validates: Requirements 6.4**
func TestProperty_AWSChatbotMatcherValidation(t *testing.T) {
	// This property tests that matchers work correctly for Chatbot properties
	// We test with IAM Role ARN which is a string matcher (simpler than array matchers)
	f := func(roleNumber uint8) bool {
		// Generate a role ARN based on the input
		roleNum := int(roleNumber) % 100 // Keep it reasonable
		iamRoleArn := "arn:aws:iam::123456789012:role/ChatbotRole-" + string(rune('0'+roleNum%10))

		configurationArn := "arn:aws:chatbot::123456789012:chat-configuration/slack/test-config"

		// Create mock system
		sys := &system.System{
			NewAWSChatbot: func(ctx context.Context, arn string, s *system.System, config util.Config) system.AWSChatbot {
				return &mockAWSChatbot{
					configurationArn:  arn,
					exists:            true,
					configurationName: "test-config",
					iamRoleArn:        iamRoleArn,
					snsTopicArns:      []string{},
				}
			},
		}

		// Create resource with IAM Role ARN matcher
		chatbot := &AWSChatbot{
			id:         configurationArn,
			Exists:     true,
			IamRoleArn: iamRoleArn,
		}

		// Validate
		results := chatbot.Validate(sys)

		// Property: For any AWS Chatbot resource with matchers,
		// validation should correctly evaluate the matcher conditions
		for _, result := range results {
			if result.Property == "iam-role-arn" && result.Result != SUCCESS {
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
