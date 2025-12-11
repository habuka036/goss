package system

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/chatbot"
	"github.com/aws/aws-sdk-go-v2/service/chatbot/types"

	util2 "github.com/goss-org/goss/util"
)

type DefAWSChatbot struct {
	configurationArn string
	client           *chatbot.Client
	system           *System
	config           util2.Config
	mu               sync.Mutex
	cached           bool
	chatbotConfig    *types.SlackChannelConfiguration
	err              error
}

func NewDefAWSChatbot(ctx context.Context, configurationArn string, system *System, config util2.Config) AWSChatbot {
	return &DefAWSChatbot{
		configurationArn: configurationArn,
		system:           system,
		config:           config,
	}
}

func (d *DefAWSChatbot) ConfigurationArn() string {
	return d.configurationArn
}

func (d *DefAWSChatbot) setup(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cached {
		return d.err
	}
	d.cached = true

	// Get AWS config
	awsConfig, err := d.system.GetAWSConfig(ctx, d.config)
	if err != nil {
		d.err = err
		return d.err
	}

	// Create Chatbot client
	d.client = chatbot.NewFromConfig(*awsConfig)

	// Get Chatbot configuration
	input := &chatbot.DescribeSlackChannelConfigurationsInput{
		ChatConfigurationArn: &d.configurationArn,
	}

	output, err := d.client.DescribeSlackChannelConfigurations(ctx, input)
	if err != nil {
		d.err = handleAWSError(err, "AWSChatbot", d.configurationArn)
		return d.err
	}

	if len(output.SlackChannelConfigurations) == 0 {
		d.err = handleAWSError(nil, "AWSChatbot", d.configurationArn)
		return d.err
	}

	d.chatbotConfig = &output.SlackChannelConfigurations[0]
	return nil
}

func (d *DefAWSChatbot) Exists() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		// If error is nil (resource not found), return false
		if err == nil {
			return false, nil
		}
		// For other errors, return the error
		return false, err
	}
	return d.chatbotConfig != nil, nil
}

func (d *DefAWSChatbot) ConfigurationName() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.chatbotConfig == nil || d.chatbotConfig.ConfigurationName == nil {
		return "", nil
	}
	return *d.chatbotConfig.ConfigurationName, nil
}

func (d *DefAWSChatbot) IamRoleArn() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.chatbotConfig == nil || d.chatbotConfig.IamRoleArn == nil {
		return "", nil
	}
	return *d.chatbotConfig.IamRoleArn, nil
}

func (d *DefAWSChatbot) SnsTopicArns() ([]string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return nil, err
	}
	if d.chatbotConfig == nil || d.chatbotConfig.SnsTopicArns == nil {
		return []string{}, nil
	}
	return d.chatbotConfig.SnsTopicArns, nil
}
