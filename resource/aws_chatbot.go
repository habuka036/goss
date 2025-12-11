package resource

import (
	"context"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

type AWSChatbot struct {
	Title             string  `json:"title,omitempty" yaml:"title,omitempty"`
	Meta              meta    `json:"meta,omitempty" yaml:"meta,omitempty"`
	id                string  `json:"-" yaml:"-"`
	ConfigurationArn  string  `json:"configuration-arn,omitempty" yaml:"configuration-arn,omitempty"`
	Exists            matcher `json:"exists" yaml:"exists"`
	ConfigurationName matcher `json:"configuration-name,omitempty" yaml:"configuration-name,omitempty"`
	IamRoleArn        matcher `json:"iam-role-arn,omitempty" yaml:"iam-role-arn,omitempty"`
	SnsTopicArns      matcher `json:"sns-topic-arns,omitempty" yaml:"sns-topic-arns,omitempty"`
	Skip              bool    `json:"skip,omitempty" yaml:"skip,omitempty"`
}

const (
	AWSChatbotResourceKey  = "aws-chatbot"
	AWSChatbotResourceName = "AWSChatbot"
)

func init() {
	registerResource(AWSChatbotResourceKey, &AWSChatbot{})
}

func (a *AWSChatbot) ID() string {
	if a.ConfigurationArn != "" && a.ConfigurationArn != a.id {
		return a.id + ": " + a.ConfigurationArn
	}
	return a.id
}

func (a *AWSChatbot) SetID(id string)  { a.id = id }
func (a *AWSChatbot) SetSkip()         { a.Skip = true }
func (a *AWSChatbot) TypeKey() string  { return AWSChatbotResourceKey }
func (a *AWSChatbot) TypeName() string { return AWSChatbotResourceName }
func (a *AWSChatbot) GetTitle() string { return a.Title }
func (a *AWSChatbot) GetMeta() meta    { return a.Meta }

func (a *AWSChatbot) GetConfigurationArn() string {
	if a.ConfigurationArn != "" {
		return a.ConfigurationArn
	}
	return a.id
}

func (a *AWSChatbot) Validate(sys *system.System) []TestResult {
	ctx := context.WithValue(context.Background(), idKey{}, a.ID())
	skip := a.Skip
	sysChatbot := sys.NewAWSChatbot(ctx, a.GetConfigurationArn(), sys, util.Config{})

	var results []TestResult
	results = append(results, ValidateValue(a, "exists", a.Exists, sysChatbot.Exists, skip))
	if shouldSkip(results) {
		skip = true
	}
	if a.ConfigurationName != nil {
		results = append(results, ValidateValue(a, "configuration-name", a.ConfigurationName, sysChatbot.ConfigurationName, skip))
	}
	if a.IamRoleArn != nil {
		results = append(results, ValidateValue(a, "iam-role-arn", a.IamRoleArn, sysChatbot.IamRoleArn, skip))
	}
	if a.SnsTopicArns != nil {
		results = append(results, ValidateValue(a, "sns-topic-arns", a.SnsTopicArns, sysChatbot.SnsTopicArns, skip))
	}
	return results
}

func NewAWSChatbot(sysChatbot system.AWSChatbot, config util.Config) (*AWSChatbot, error) {
	configurationArn := sysChatbot.ConfigurationArn()
	exists, err := sysChatbot.Exists()
	if err != nil {
		return nil, err
	}

	chatbot := &AWSChatbot{
		id:     configurationArn,
		Exists: exists,
	}

	if !contains(config.IgnoreList, "configuration-name") {
		if configurationName, err := sysChatbot.ConfigurationName(); err == nil {
			chatbot.ConfigurationName = configurationName
		}
	}
	if !contains(config.IgnoreList, "iam-role-arn") {
		if iamRoleArn, err := sysChatbot.IamRoleArn(); err == nil {
			chatbot.IamRoleArn = iamRoleArn
		}
	}
	if !contains(config.IgnoreList, "sns-topic-arns") {
		if snsTopicArns, err := sysChatbot.SnsTopicArns(); err == nil {
			chatbot.SnsTopicArns = snsTopicArns
		}
	}

	return chatbot, nil
}
