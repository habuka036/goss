package resource

import (
	"context"
	"testing"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

func TestNewAWSChatbot(t *testing.T) {
	tests := []struct {
		name    string
		mock    *mockAWSChatbot
		config  util.Config
		wantErr bool
	}{
		{
			name: "successful creation with all properties",
			mock: &mockAWSChatbot{
				configurationArn:  "arn:aws:chatbot::123456789012:chat-configuration/slack/test-config",
				exists:            true,
				configurationName: "test-config",
				iamRoleArn:        "arn:aws:iam::123456789012:role/ChatbotRole",
				snsTopicArns: []string{
					"arn:aws:sns:us-east-1:123456789012:my-topic",
				},
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "configuration does not exist",
			mock: &mockAWSChatbot{
				configurationArn: "arn:aws:chatbot::123456789012:chat-configuration/slack/nonexistent",
				exists:           false,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "with ignore list",
			mock: &mockAWSChatbot{
				configurationArn:  "arn:aws:chatbot::123456789012:chat-configuration/slack/test-config",
				exists:            true,
				configurationName: "test-config",
				iamRoleArn:        "arn:aws:iam::123456789012:role/ChatbotRole",
			},
			config: util.Config{
				IgnoreList: []string{"configuration-name", "iam-role-arn"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chatbot, err := NewAWSChatbot(tt.mock, tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAWSChatbot() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}

			if chatbot.id != tt.mock.configurationArn {
				t.Errorf("NewAWSChatbot() id = %v, want %v", chatbot.id, tt.mock.configurationArn)
			}

			if chatbot.Exists != tt.mock.exists {
				t.Errorf("NewAWSChatbot() Exists = %v, want %v", chatbot.Exists, tt.mock.exists)
			}

			// Check that ignored properties are not set
			if contains(tt.config.IgnoreList, "configuration-name") && chatbot.ConfigurationName != nil {
				t.Errorf("NewAWSChatbot() ConfigurationName should be nil when in ignore list")
			}
			if contains(tt.config.IgnoreList, "iam-role-arn") && chatbot.IamRoleArn != nil {
				t.Errorf("NewAWSChatbot() IamRoleArn should be nil when in ignore list")
			}
		})
	}
}

func TestAWSChatbotID(t *testing.T) {
	tests := []struct {
		name       string
		chatbot    *AWSChatbot
		expectedID string
	}{
		{
			name: "ID with configuration ARN",
			chatbot: &AWSChatbot{
				id:               "my-config",
				ConfigurationArn: "arn:aws:chatbot::123456789012:chat-configuration/slack/my-config",
			},
			expectedID: "my-config: arn:aws:chatbot::123456789012:chat-configuration/slack/my-config",
		},
		{
			name: "ID without configuration ARN",
			chatbot: &AWSChatbot{
				id: "my-config",
			},
			expectedID: "my-config",
		},
		{
			name: "ID when configuration ARN equals id",
			chatbot: &AWSChatbot{
				id:               "my-config",
				ConfigurationArn: "my-config",
			},
			expectedID: "my-config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.chatbot.ID(); got != tt.expectedID {
				t.Errorf("AWSChatbot.ID() = %v, want %v", got, tt.expectedID)
			}
		})
	}
}

func TestAWSChatbotResourceMethods(t *testing.T) {
	chatbot := &AWSChatbot{
		id:    "test-config",
		Title: "Test Chatbot",
		Meta:  meta{"key": "value"},
	}

	if chatbot.TypeKey() != AWSChatbotResourceKey {
		t.Errorf("TypeKey() = %v, want %v", chatbot.TypeKey(), AWSChatbotResourceKey)
	}

	if chatbot.TypeName() != AWSChatbotResourceName {
		t.Errorf("TypeName() = %v, want %v", chatbot.TypeName(), AWSChatbotResourceName)
	}

	if chatbot.GetTitle() != "Test Chatbot" {
		t.Errorf("GetTitle() = %v, want %v", chatbot.GetTitle(), "Test Chatbot")
	}

	if chatbot.GetMeta()["key"] != "value" {
		t.Errorf("GetMeta() = %v, want %v", chatbot.GetMeta(), meta{"key": "value"})
	}

	chatbot.SetID("new-id")
	if chatbot.id != "new-id" {
		t.Errorf("SetID() failed, id = %v, want %v", chatbot.id, "new-id")
	}

	chatbot.SetSkip()
	if !chatbot.Skip {
		t.Errorf("SetSkip() failed, Skip = %v, want true", chatbot.Skip)
	}
}

func TestAWSChatbotGetConfigurationArn(t *testing.T) {
	tests := []struct {
		name     string
		chatbot  *AWSChatbot
		expected string
	}{
		{
			name: "with configuration ARN set",
			chatbot: &AWSChatbot{
				id:               "test-id",
				ConfigurationArn: "arn:aws:chatbot::123456789012:chat-configuration/slack/my-config",
			},
			expected: "arn:aws:chatbot::123456789012:chat-configuration/slack/my-config",
		},
		{
			name: "without configuration ARN",
			chatbot: &AWSChatbot{
				id: "test-id",
			},
			expected: "test-id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.chatbot.GetConfigurationArn(); got != tt.expected {
				t.Errorf("GetConfigurationArn() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAWSChatbotValidate(t *testing.T) {
	// Create a mock system
	sys := &system.System{
		NewAWSChatbot: func(ctx context.Context, configurationArn string, s *system.System, config util.Config) system.AWSChatbot {
			return &mockAWSChatbot{
				configurationArn:  configurationArn,
				exists:            true,
				configurationName: "test-config",
				iamRoleArn:        "arn:aws:iam::123456789012:role/ChatbotRole",
				snsTopicArns: []string{
					"arn:aws:sns:us-east-1:123456789012:my-topic",
				},
			}
		},
	}

	chatbot := &AWSChatbot{
		id:                "arn:aws:chatbot::123456789012:chat-configuration/slack/test-config",
		Exists:            true,
		ConfigurationName: "test-config",
		IamRoleArn:        "arn:aws:iam::123456789012:role/ChatbotRole",
	}

	results := chatbot.Validate(sys)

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
