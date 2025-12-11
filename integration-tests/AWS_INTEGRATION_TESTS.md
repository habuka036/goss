# AWS Integration Tests

This document describes how to run the AWS integration tests for Goss.

## Overview

The AWS integration tests verify end-to-end functionality with real AWS resources. These tests are disabled by default and must be explicitly enabled using an environment variable.

## Prerequisites

### 1. AWS Credentials

You need valid AWS credentials configured. The tests use the AWS SDK's default credential chain, which checks:

1. Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`)
2. Shared credentials file (`~/.aws/credentials`)
3. IAM role (when running on EC2, ECS, or Lambda)

### 2. AWS Resources

You must have the following AWS resources created in your account:

- **Lambda Function**: A Lambda function for testing
- **KMS Key**: A KMS key (can use alias like `alias/test-key`)
- **ECR Repository**: An ECR repository
- **EventBridge Rule**: An EventBridge rule
- **CloudWatch Alarm**: A CloudWatch alarm
- **Chatbot Configuration**: An AWS Chatbot configuration (optional)

### 3. IAM Permissions

The AWS credentials must have the following permissions:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "lambda:GetFunction",
        "lambda:GetFunctionConfiguration",
        "kms:DescribeKey",
        "kms:GetKeyRotationStatus",
        "ecr:DescribeRepositories",
        "ecr:DescribeImages",
        "events:DescribeRule",
        "cloudwatch:DescribeAlarms",
        "chatbot:DescribeSlackChannelConfigurations"
      ],
      "Resource": "*"
    }
  ]
}
```

## Running the Tests

### Basic Usage

```bash
# Enable integration tests
export GOSS_AWS_INTEGRATION_TEST=1

# Set AWS region (optional, defaults to SDK default)
export AWS_REGION=us-east-1

# Set AWS profile (optional, defaults to SDK default)
export AWS_PROFILE=my-profile

# Set resource identifiers
export TEST_LAMBDA_FUNCTION=my-test-function
export TEST_KMS_KEY=alias/my-test-key
export TEST_ECR_REPOSITORY=my-test-repo
export TEST_EVENTBRIDGE_RULE=my-test-rule
export TEST_CLOUDWATCH_ALARM=my-test-alarm
export TEST_CHATBOT_ARN=arn:aws:chatbot::123456789012:chat-configuration/slack/my-config

# Run the integration tests
go test -v -run TestAWSIntegration ./...
```

### Running Individual Service Tests

You can run tests for specific AWS services:

```bash
# Test only Lambda
export GOSS_AWS_INTEGRATION_TEST=1
export TEST_LAMBDA_FUNCTION=my-function
go test -v -run TestAWSIntegration/Lambda ./...

# Test only KMS
export GOSS_AWS_INTEGRATION_TEST=1
export TEST_KMS_KEY=alias/my-key
go test -v -run TestAWSIntegration/KMS ./...

# Test only ECR
export GOSS_AWS_INTEGRATION_TEST=1
export TEST_ECR_REPOSITORY=my-repo
go test -v -run TestAWSIntegration/ECR ./...
```

### Skipping Tests

If you don't set a specific resource environment variable, that test will be skipped:

```bash
# This will skip all AWS integration tests
go test -v -run TestAWSIntegration ./...

# This will run only Lambda tests, skipping others
export GOSS_AWS_INTEGRATION_TEST=1
export TEST_LAMBDA_FUNCTION=my-function
go test -v -run TestAWSIntegration ./...
```

## Test Coverage

The integration tests verify:

1. **Resource Retrieval**: Each AWS service can retrieve resource configuration
2. **Property Access**: All resource properties can be accessed without errors
3. **Validation**: The validation logic works correctly with real AWS data
4. **GossConfig Integration**: AWS resources can be added to GossConfig
5. **Add Command**: The `goss add` command functionality works with AWS resources

## Example Test Setup

Here's a complete example of setting up and running the tests:

```bash
#!/bin/bash

# Configure AWS credentials (choose one method)
export AWS_ACCESS_KEY_ID=your-access-key
export AWS_SECRET_ACCESS_KEY=your-secret-key
# OR use a profile
export AWS_PROFILE=test-profile

# Set region
export AWS_REGION=us-east-1

# Enable integration tests
export GOSS_AWS_INTEGRATION_TEST=1

# Set test resources
export TEST_LAMBDA_FUNCTION=goss-test-function
export TEST_KMS_KEY=alias/goss-test-key
export TEST_ECR_REPOSITORY=goss-test-repo
export TEST_EVENTBRIDGE_RULE=goss-test-rule
export TEST_CLOUDWATCH_ALARM=goss-test-alarm

# Run tests
go test -v -run TestAWSIntegration ./...
```

## Creating Test Resources

You can use the following AWS CLI commands to create test resources:

### Lambda Function

```bash
# Create a simple Lambda function
aws lambda create-function \
  --function-name goss-test-function \
  --runtime python3.11 \
  --role arn:aws:iam::123456789012:role/lambda-role \
  --handler index.handler \
  --zip-file fileb://function.zip \
  --memory-size 512 \
  --timeout 30
```

### KMS Key

```bash
# Create a KMS key
aws kms create-key \
  --description "Goss integration test key"

# Create an alias
aws kms create-alias \
  --alias-name alias/goss-test-key \
  --target-key-id <key-id>

# Enable key rotation
aws kms enable-key-rotation \
  --key-id <key-id>
```

### ECR Repository

```bash
# Create an ECR repository
aws ecr create-repository \
  --repository-name goss-test-repo \
  --image-scanning-configuration scanOnPush=true \
  --image-tag-mutability IMMUTABLE
```

### EventBridge Rule

```bash
# Create an EventBridge rule
aws events put-rule \
  --name goss-test-rule \
  --event-pattern '{"source":["aws.ec2"]}' \
  --state ENABLED
```

### CloudWatch Alarm

```bash
# Create a CloudWatch alarm
aws cloudwatch put-metric-alarm \
  --alarm-name goss-test-alarm \
  --alarm-description "Goss integration test alarm" \
  --metric-name CPUUtilization \
  --namespace AWS/EC2 \
  --statistic Average \
  --period 300 \
  --evaluation-periods 1 \
  --threshold 80 \
  --comparison-operator GreaterThanThreshold \
  --actions-enabled
```

## Troubleshooting

### Tests are Skipped

If all tests are skipped, ensure `GOSS_AWS_INTEGRATION_TEST=1` is set:

```bash
export GOSS_AWS_INTEGRATION_TEST=1
```

### Authentication Errors

If you see authentication errors:

1. Verify your AWS credentials are configured correctly
2. Check that the credentials have the required IAM permissions
3. Try using a specific profile: `export AWS_PROFILE=your-profile`

### Resource Not Found Errors

If tests fail with "resource not found":

1. Verify the resource exists in your AWS account
2. Check that you're using the correct region
3. Ensure the resource identifier is correct (name, ARN, etc.)

### Permission Denied Errors

If you see permission errors:

1. Review the IAM permissions listed above
2. Ensure your credentials have the necessary permissions
3. Check CloudTrail logs for detailed error information

## CI/CD Integration

For CI/CD pipelines, you can:

1. **Skip integration tests by default**: Don't set `GOSS_AWS_INTEGRATION_TEST=1`
2. **Run in a dedicated job**: Create a separate CI job that runs only integration tests
3. **Use temporary resources**: Create test resources before the test run and clean them up after

Example GitHub Actions workflow:

```yaml
name: AWS Integration Tests

on:
  workflow_dispatch:  # Manual trigger only

jobs:
  integration-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Configure AWS credentials
        uses: aws-actions/configure-aws-credentials@v2
        with:
          aws-access-key-id: ${{ secrets.AWS_ACCESS_KEY_ID }}
          aws-secret-access-key: ${{ secrets.AWS_SECRET_ACCESS_KEY }}
          aws-region: us-east-1
      
      - name: Run integration tests
        env:
          GOSS_AWS_INTEGRATION_TEST: 1
          TEST_LAMBDA_FUNCTION: ${{ secrets.TEST_LAMBDA_FUNCTION }}
          TEST_KMS_KEY: ${{ secrets.TEST_KMS_KEY }}
          TEST_ECR_REPOSITORY: ${{ secrets.TEST_ECR_REPOSITORY }}
          TEST_EVENTBRIDGE_RULE: ${{ secrets.TEST_EVENTBRIDGE_RULE }}
          TEST_CLOUDWATCH_ALARM: ${{ secrets.TEST_CLOUDWATCH_ALARM }}
        run: go test -v -run TestAWSIntegration ./...
```

## Cost Considerations

Running these integration tests will incur minimal AWS costs:

- Lambda: Free tier covers 1M requests/month
- KMS: $1/month per key
- ECR: $0.10/GB/month for storage
- EventBridge: Free for AWS service events
- CloudWatch: Free tier covers 10 alarms

The tests make only a few API calls per run, so costs should be negligible.
