package goss

import (
	"context"
	"os"
	"testing"

	"github.com/goss-org/goss/resource"
	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// TestAWSIntegration runs end-to-end integration tests with real AWS resources.
// These tests are only executed when GOSS_AWS_INTEGRATION_TEST=1 is set.
//
// Prerequisites:
// - Valid AWS credentials configured (via environment, ~/.aws/credentials, or IAM role)
// - AWS resources must exist with the names/IDs specified in the test environment variables
// - Required IAM permissions for all tested services
//
// Environment variables:
// - GOSS_AWS_INTEGRATION_TEST=1 (required to enable these tests)
// - AWS_REGION (optional, defaults to SDK default)
// - AWS_PROFILE (optional, defaults to SDK default)
// - TEST_LAMBDA_FUNCTION (Lambda function name for testing)
// - TEST_KMS_KEY (KMS key ID or alias for testing)
// - TEST_ECR_REPOSITORY (ECR repository name for testing)
// - TEST_EVENTBRIDGE_RULE (EventBridge rule name for testing)
// - TEST_CLOUDWATCH_ALARM (CloudWatch alarm name for testing)
// - TEST_CHATBOT_ARN (Chatbot configuration ARN for testing)
func TestAWSIntegration(t *testing.T) {
	if os.Getenv("GOSS_AWS_INTEGRATION_TEST") != "1" {
		t.Skip("Skipping AWS integration tests. Set GOSS_AWS_INTEGRATION_TEST=1 to enable.")
	}

	// Run all integration tests
	t.Run("Lambda", testLambdaIntegration)
	t.Run("KMS", testKMSIntegration)
	t.Run("ECR", testECRIntegration)
	t.Run("EventBridge", testEventBridgeIntegration)
	t.Run("CloudWatchAlarm", testCloudWatchAlarmIntegration)
	t.Run("Chatbot", testChatbotIntegration)
	t.Run("GossConfig", testGossConfigIntegration)
	t.Run("AddCommand", testAddCommandIntegration)
}

func testLambdaIntegration(t *testing.T) {
	functionName := os.Getenv("TEST_LAMBDA_FUNCTION")
	if functionName == "" {
		t.Skip("TEST_LAMBDA_FUNCTION not set, skipping Lambda integration test")
	}

	ctx := context.Background()
	cfg := util.Config{
		AWSRegion:  os.Getenv("AWS_REGION"),
		AWSProfile: os.Getenv("AWS_PROFILE"),
	}

	sys := &system.System{}
	sys.NewAWSLambda = system.NewDefAWSLambda

	// Test retrieving Lambda function configuration
	lambda := sys.NewAWSLambda(ctx, functionName, sys, cfg)
	if lambda == nil {
		t.Fatal("Failed to create Lambda resource")
	}

	// Test Exists
	exists, err := lambda.Exists()
	if err != nil {
		t.Fatalf("Lambda.Exists() error: %v", err)
	}
	if !exists {
		t.Errorf("Lambda function %s should exist", functionName)
	}

	// Test Runtime
	runtime, err := lambda.Runtime()
	if err != nil {
		t.Fatalf("Lambda.Runtime() error: %v", err)
	}
	if runtime == "" {
		t.Error("Lambda runtime should not be empty")
	}
	t.Logf("Lambda runtime: %s", runtime)

	// Test MemorySize
	memorySize, err := lambda.MemorySize()
	if err != nil {
		t.Fatalf("Lambda.MemorySize() error: %v", err)
	}
	if memorySize <= 0 {
		t.Error("Lambda memory size should be positive")
	}
	t.Logf("Lambda memory size: %d MB", memorySize)

	// Test Timeout
	timeout, err := lambda.Timeout()
	if err != nil {
		t.Fatalf("Lambda.Timeout() error: %v", err)
	}
	if timeout <= 0 {
		t.Error("Lambda timeout should be positive")
	}
	t.Logf("Lambda timeout: %d seconds", timeout)

	// Test Handler
	handler, err := lambda.Handler()
	if err != nil {
		t.Fatalf("Lambda.Handler() error: %v", err)
	}
	if handler == "" {
		t.Error("Lambda handler should not be empty")
	}
	t.Logf("Lambda handler: %s", handler)

	// Test Environment
	env, err := lambda.Environment()
	if err != nil {
		t.Fatalf("Lambda.Environment() error: %v", err)
	}
	t.Logf("Lambda environment variables: %d", len(env))

	// Test resource validation
	lambdaResource := &resource.AWSLambda{}
	lambdaResource.SetID(functionName)
	lambdaResource.Exists = true

	results := lambdaResource.Validate(sys)
	if len(results) == 0 {
		t.Error("Validate() should return results")
	}

	for _, result := range results {
		if result.Result != resource.SUCCESS {
			t.Errorf("Validation failed for property %s: %s", result.Property, result.Err)
		}
	}
}

func testKMSIntegration(t *testing.T) {
	keyID := os.Getenv("TEST_KMS_KEY")
	if keyID == "" {
		t.Skip("TEST_KMS_KEY not set, skipping KMS integration test")
	}

	ctx := context.Background()
	cfg := util.Config{
		AWSRegion:  os.Getenv("AWS_REGION"),
		AWSProfile: os.Getenv("AWS_PROFILE"),
	}

	sys := &system.System{}
	sys.NewAWSKMS = system.NewDefAWSKMS

	// Test retrieving KMS key metadata
	kms := sys.NewAWSKMS(ctx, keyID, sys, cfg)
	if kms == nil {
		t.Fatal("Failed to create KMS resource")
	}

	// Test Exists
	exists, err := kms.Exists()
	if err != nil {
		t.Fatalf("KMS.Exists() error: %v", err)
	}
	if !exists {
		t.Errorf("KMS key %s should exist", keyID)
	}

	// Test KeyState
	keyState, err := kms.KeyState()
	if err != nil {
		t.Fatalf("KMS.KeyState() error: %v", err)
	}
	if keyState == "" {
		t.Error("KMS key state should not be empty")
	}
	t.Logf("KMS key state: %s", keyState)

	// Test KeyUsage
	keyUsage, err := kms.KeyUsage()
	if err != nil {
		t.Fatalf("KMS.KeyUsage() error: %v", err)
	}
	if keyUsage == "" {
		t.Error("KMS key usage should not be empty")
	}
	t.Logf("KMS key usage: %s", keyUsage)

	// Test Enabled
	enabled, err := kms.Enabled()
	if err != nil {
		t.Fatalf("KMS.Enabled() error: %v", err)
	}
	t.Logf("KMS key enabled: %v", enabled)

	// Test RotationEnabled
	rotationEnabled, err := kms.RotationEnabled()
	if err != nil {
		t.Fatalf("KMS.RotationEnabled() error: %v", err)
	}
	t.Logf("KMS key rotation enabled: %v", rotationEnabled)

	// Test resource validation
	kmsResource := &resource.AWSKMS{}
	kmsResource.SetID(keyID)
	kmsResource.Exists = true

	results := kmsResource.Validate(sys)
	if len(results) == 0 {
		t.Error("Validate() should return results")
	}

	for _, result := range results {
		if result.Result != resource.SUCCESS {
			t.Errorf("Validation failed for property %s: %s", result.Property, result.Err)
		}
	}
}

func testECRIntegration(t *testing.T) {
	repositoryName := os.Getenv("TEST_ECR_REPOSITORY")
	if repositoryName == "" {
		t.Skip("TEST_ECR_REPOSITORY not set, skipping ECR integration test")
	}

	ctx := context.Background()
	cfg := util.Config{
		AWSRegion:  os.Getenv("AWS_REGION"),
		AWSProfile: os.Getenv("AWS_PROFILE"),
	}

	sys := &system.System{}
	sys.NewAWSECR = system.NewDefAWSECR

	// Test retrieving ECR repository configuration
	ecr := sys.NewAWSECR(ctx, repositoryName, sys, cfg)
	if ecr == nil {
		t.Fatal("Failed to create ECR resource")
	}

	// Test Exists
	exists, err := ecr.Exists()
	if err != nil {
		t.Fatalf("ECR.Exists() error: %v", err)
	}
	if !exists {
		t.Errorf("ECR repository %s should exist", repositoryName)
	}

	// Test ScanOnPush
	scanOnPush, err := ecr.ScanOnPush()
	if err != nil {
		t.Fatalf("ECR.ScanOnPush() error: %v", err)
	}
	t.Logf("ECR scan on push: %v", scanOnPush)

	// Test ImageTagMutability
	mutability, err := ecr.ImageTagMutability()
	if err != nil {
		t.Fatalf("ECR.ImageTagMutability() error: %v", err)
	}
	if mutability == "" {
		t.Error("ECR image tag mutability should not be empty")
	}
	t.Logf("ECR image tag mutability: %s", mutability)

	// Test ImageCount
	imageCount, err := ecr.ImageCount()
	if err != nil {
		t.Fatalf("ECR.ImageCount() error: %v", err)
	}
	t.Logf("ECR image count: %d", imageCount)

	// Test resource validation
	ecrResource := &resource.AWSECR{}
	ecrResource.SetID(repositoryName)
	ecrResource.Exists = true

	results := ecrResource.Validate(sys)
	if len(results) == 0 {
		t.Error("Validate() should return results")
	}

	for _, result := range results {
		if result.Result != resource.SUCCESS {
			t.Errorf("Validation failed for property %s: %s", result.Property, result.Err)
		}
	}
}

func testEventBridgeIntegration(t *testing.T) {
	ruleName := os.Getenv("TEST_EVENTBRIDGE_RULE")
	if ruleName == "" {
		t.Skip("TEST_EVENTBRIDGE_RULE not set, skipping EventBridge integration test")
	}

	ctx := context.Background()
	cfg := util.Config{
		AWSRegion:  os.Getenv("AWS_REGION"),
		AWSProfile: os.Getenv("AWS_PROFILE"),
	}

	sys := &system.System{}
	sys.NewAWSEventBridge = system.NewDefAWSEventBridge

	// Test retrieving EventBridge rule configuration
	eventBridge := sys.NewAWSEventBridge(ctx, ruleName, sys, cfg)
	if eventBridge == nil {
		t.Fatal("Failed to create EventBridge resource")
	}

	// Test Exists
	exists, err := eventBridge.Exists()
	if err != nil {
		t.Fatalf("EventBridge.Exists() error: %v", err)
	}
	if !exists {
		t.Errorf("EventBridge rule %s should exist", ruleName)
	}

	// Test Enabled
	enabled, err := eventBridge.Enabled()
	if err != nil {
		t.Fatalf("EventBridge.Enabled() error: %v", err)
	}
	t.Logf("EventBridge rule enabled: %v", enabled)

	// Test State
	state, err := eventBridge.State()
	if err != nil {
		t.Fatalf("EventBridge.State() error: %v", err)
	}
	if state == "" {
		t.Error("EventBridge rule state should not be empty")
	}
	t.Logf("EventBridge rule state: %s", state)

	// Test EventPattern (may be empty for schedule-based rules)
	eventPattern, err := eventBridge.EventPattern()
	if err != nil {
		t.Fatalf("EventBridge.EventPattern() error: %v", err)
	}
	t.Logf("EventBridge event pattern length: %d", len(eventPattern))

	// Test ScheduleExpression (may be empty for event-based rules)
	scheduleExpr, err := eventBridge.ScheduleExpression()
	if err != nil {
		t.Fatalf("EventBridge.ScheduleExpression() error: %v", err)
	}
	t.Logf("EventBridge schedule expression: %s", scheduleExpr)

	// Test resource validation
	eventBridgeResource := &resource.AWSEventBridge{}
	eventBridgeResource.SetID(ruleName)
	eventBridgeResource.Exists = true

	results := eventBridgeResource.Validate(sys)
	if len(results) == 0 {
		t.Error("Validate() should return results")
	}

	for _, result := range results {
		if result.Result != resource.SUCCESS {
			t.Errorf("Validation failed for property %s: %s", result.Property, result.Err)
		}
	}
}

func testCloudWatchAlarmIntegration(t *testing.T) {
	alarmName := os.Getenv("TEST_CLOUDWATCH_ALARM")
	if alarmName == "" {
		t.Skip("TEST_CLOUDWATCH_ALARM not set, skipping CloudWatch Alarm integration test")
	}

	ctx := context.Background()
	cfg := util.Config{
		AWSRegion:  os.Getenv("AWS_REGION"),
		AWSProfile: os.Getenv("AWS_PROFILE"),
	}

	sys := &system.System{}
	sys.NewAWSAlarm = system.NewDefAWSAlarm

	// Test retrieving CloudWatch Alarm configuration
	alarm := sys.NewAWSAlarm(ctx, alarmName, sys, cfg)
	if alarm == nil {
		t.Fatal("Failed to create CloudWatch Alarm resource")
	}

	// Test Exists
	exists, err := alarm.Exists()
	if err != nil {
		t.Fatalf("Alarm.Exists() error: %v", err)
	}
	if !exists {
		t.Errorf("CloudWatch Alarm %s should exist", alarmName)
	}

	// Test State
	state, err := alarm.State()
	if err != nil {
		t.Fatalf("Alarm.State() error: %v", err)
	}
	if state == "" {
		t.Error("Alarm state should not be empty")
	}
	t.Logf("Alarm state: %s", state)

	// Test MetricName
	metricName, err := alarm.MetricName()
	if err != nil {
		t.Fatalf("Alarm.MetricName() error: %v", err)
	}
	if metricName == "" {
		t.Error("Alarm metric name should not be empty")
	}
	t.Logf("Alarm metric name: %s", metricName)

	// Test ComparisonOperator
	comparisonOp, err := alarm.ComparisonOperator()
	if err != nil {
		t.Fatalf("Alarm.ComparisonOperator() error: %v", err)
	}
	if comparisonOp == "" {
		t.Error("Alarm comparison operator should not be empty")
	}
	t.Logf("Alarm comparison operator: %s", comparisonOp)

	// Test Threshold
	threshold, err := alarm.Threshold()
	if err != nil {
		t.Fatalf("Alarm.Threshold() error: %v", err)
	}
	t.Logf("Alarm threshold: %f", threshold)

	// Test ActionsEnabled
	actionsEnabled, err := alarm.ActionsEnabled()
	if err != nil {
		t.Fatalf("Alarm.ActionsEnabled() error: %v", err)
	}
	t.Logf("Alarm actions enabled: %v", actionsEnabled)

	// Test resource validation
	alarmResource := &resource.AWSAlarm{}
	alarmResource.SetID(alarmName)
	alarmResource.Exists = true

	results := alarmResource.Validate(sys)
	if len(results) == 0 {
		t.Error("Validate() should return results")
	}

	for _, result := range results {
		if result.Result != resource.SUCCESS {
			t.Errorf("Validation failed for property %s: %s", result.Property, result.Err)
		}
	}
}

func testChatbotIntegration(t *testing.T) {
	chatbotARN := os.Getenv("TEST_CHATBOT_ARN")
	if chatbotARN == "" {
		t.Skip("TEST_CHATBOT_ARN not set, skipping Chatbot integration test")
	}

	ctx := context.Background()
	cfg := util.Config{
		AWSRegion:  os.Getenv("AWS_REGION"),
		AWSProfile: os.Getenv("AWS_PROFILE"),
	}

	sys := &system.System{}
	sys.NewAWSChatbot = system.NewDefAWSChatbot

	// Test retrieving Chatbot configuration
	chatbot := sys.NewAWSChatbot(ctx, chatbotARN, sys, cfg)
	if chatbot == nil {
		t.Fatal("Failed to create Chatbot resource")
	}

	// Test Exists
	exists, err := chatbot.Exists()
	if err != nil {
		t.Fatalf("Chatbot.Exists() error: %v", err)
	}
	if !exists {
		t.Errorf("Chatbot configuration %s should exist", chatbotARN)
	}

	// Test ConfigurationName
	configName, err := chatbot.ConfigurationName()
	if err != nil {
		t.Fatalf("Chatbot.ConfigurationName() error: %v", err)
	}
	if configName == "" {
		t.Error("Chatbot configuration name should not be empty")
	}
	t.Logf("Chatbot configuration name: %s", configName)

	// Test IamRoleArn
	iamRoleArn, err := chatbot.IamRoleArn()
	if err != nil {
		t.Fatalf("Chatbot.IamRoleArn() error: %v", err)
	}
	if iamRoleArn == "" {
		t.Error("Chatbot IAM role ARN should not be empty")
	}
	t.Logf("Chatbot IAM role ARN: %s", iamRoleArn)

	// Test SnsTopicArns
	snsTopicArns, err := chatbot.SnsTopicArns()
	if err != nil {
		t.Fatalf("Chatbot.SnsTopicArns() error: %v", err)
	}
	t.Logf("Chatbot SNS topic ARNs: %d", len(snsTopicArns))

	// Test resource validation
	chatbotResource := &resource.AWSChatbot{}
	chatbotResource.SetID(chatbotARN)
	chatbotResource.Exists = true

	results := chatbotResource.Validate(sys)
	if len(results) == 0 {
		t.Error("Validate() should return results")
	}

	for _, result := range results {
		if result.Result != resource.SUCCESS {
			t.Errorf("Validation failed for property %s: %s", result.Property, result.Err)
		}
	}
}

func testGossConfigIntegration(t *testing.T) {
	// Test that GossConfig can serialize and deserialize AWS resources
	config := NewGossConfig()

	// Add Lambda resource
	lambdaFunc := os.Getenv("TEST_LAMBDA_FUNCTION")
	if lambdaFunc != "" {
		lambda := &resource.AWSLambda{}
		lambda.SetID(lambdaFunc)
		lambda.Exists = true
		config.AWSLambdas[lambdaFunc] = lambda
	}

	// Add KMS resource
	kmsKey := os.Getenv("TEST_KMS_KEY")
	if kmsKey != "" {
		kms := &resource.AWSKMS{}
		kms.SetID(kmsKey)
		kms.Exists = true
		config.AWSKMSs[kmsKey] = kms
	}

	// Add ECR resource
	ecrRepo := os.Getenv("TEST_ECR_REPOSITORY")
	if ecrRepo != "" {
		ecr := &resource.AWSECR{}
		ecr.SetID(ecrRepo)
		ecr.Exists = true
		config.AWSECRs[ecrRepo] = ecr
	}

	// Test Resources() method includes AWS resources
	allResources := config.Resources()
	awsResourceCount := 0
	for _, res := range allResources {
		switch res.TypeKey() {
		case resource.AWSLambdaResourceKey,
			resource.AWSKMSResourceKey,
			resource.AWSECRResourceKey,
			resource.AWSEventBridgeResourceKey,
			resource.AWSAlarmResourceKey,
			resource.AWSChatbotResourceKey:
			awsResourceCount++
		}
	}

	if awsResourceCount == 0 && (lambdaFunc != "" || kmsKey != "" || ecrRepo != "") {
		t.Error("GossConfig.Resources() should include AWS resources")
	}

	t.Logf("GossConfig contains %d AWS resources", awsResourceCount)
}

func testAddCommandIntegration(t *testing.T) {
	// This test verifies that the add command can retrieve and add AWS resources
	// It doesn't actually execute the CLI, but tests the underlying functionality

	ctx := context.Background()
	cfg := util.Config{
		AWSRegion:  os.Getenv("AWS_REGION"),
		AWSProfile: os.Getenv("AWS_PROFILE"),
	}

	sys := &system.System{}
	sys.NewAWSLambda = system.NewDefAWSLambda
	sys.NewAWSKMS = system.NewDefAWSKMS
	sys.NewAWSECR = system.NewDefAWSECR
	sys.NewAWSEventBridge = system.NewDefAWSEventBridge
	sys.NewAWSAlarm = system.NewDefAWSAlarm
	sys.NewAWSChatbot = system.NewDefAWSChatbot

	// Test Lambda add
	if lambdaFunc := os.Getenv("TEST_LAMBDA_FUNCTION"); lambdaFunc != "" {
		lambda := sys.NewAWSLambda(ctx, lambdaFunc, sys, cfg)
		exists, err := lambda.Exists()
		if err != nil {
			t.Errorf("Failed to check Lambda existence for add: %v", err)
		}
		if !exists {
			t.Errorf("Lambda function %s should exist for add command", lambdaFunc)
		}
		t.Logf("Add command can retrieve Lambda: %s", lambdaFunc)
	}

	// Test KMS add
	if kmsKey := os.Getenv("TEST_KMS_KEY"); kmsKey != "" {
		kms := sys.NewAWSKMS(ctx, kmsKey, sys, cfg)
		exists, err := kms.Exists()
		if err != nil {
			t.Errorf("Failed to check KMS existence for add: %v", err)
		}
		if !exists {
			t.Errorf("KMS key %s should exist for add command", kmsKey)
		}
		t.Logf("Add command can retrieve KMS: %s", kmsKey)
	}

	// Test ECR add
	if ecrRepo := os.Getenv("TEST_ECR_REPOSITORY"); ecrRepo != "" {
		ecr := sys.NewAWSECR(ctx, ecrRepo, sys, cfg)
		exists, err := ecr.Exists()
		if err != nil {
			t.Errorf("Failed to check ECR existence for add: %v", err)
		}
		if !exists {
			t.Errorf("ECR repository %s should exist for add command", ecrRepo)
		}
		t.Logf("Add command can retrieve ECR: %s", ecrRepo)
	}

	// Test EventBridge add
	if ruleName := os.Getenv("TEST_EVENTBRIDGE_RULE"); ruleName != "" {
		eventBridge := sys.NewAWSEventBridge(ctx, ruleName, sys, cfg)
		exists, err := eventBridge.Exists()
		if err != nil {
			t.Errorf("Failed to check EventBridge existence for add: %v", err)
		}
		if !exists {
			t.Errorf("EventBridge rule %s should exist for add command", ruleName)
		}
		t.Logf("Add command can retrieve EventBridge: %s", ruleName)
	}

	// Test CloudWatch Alarm add
	if alarmName := os.Getenv("TEST_CLOUDWATCH_ALARM"); alarmName != "" {
		alarm := sys.NewAWSAlarm(ctx, alarmName, sys, cfg)
		exists, err := alarm.Exists()
		if err != nil {
			t.Errorf("Failed to check Alarm existence for add: %v", err)
		}
		if !exists {
			t.Errorf("CloudWatch Alarm %s should exist for add command", alarmName)
		}
		t.Logf("Add command can retrieve Alarm: %s", alarmName)
	}

	// Test Chatbot add
	if chatbotARN := os.Getenv("TEST_CHATBOT_ARN"); chatbotARN != "" {
		chatbot := sys.NewAWSChatbot(ctx, chatbotARN, sys, cfg)
		exists, err := chatbot.Exists()
		if err != nil {
			t.Errorf("Failed to check Chatbot existence for add: %v", err)
		}
		if !exists {
			t.Errorf("Chatbot configuration %s should exist for add command", chatbotARN)
		}
		t.Logf("Add command can retrieve Chatbot: %s", chatbotARN)
	}
}
