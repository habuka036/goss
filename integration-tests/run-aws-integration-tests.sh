#!/bin/bash
# Script to run AWS integration tests for Goss
# This script helps set up the environment and run the integration tests

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}=== Goss AWS Integration Tests ===${NC}"
echo ""

# Check if integration tests are enabled
if [ "$GOSS_AWS_INTEGRATION_TEST" != "1" ]; then
    echo -e "${YELLOW}Warning: GOSS_AWS_INTEGRATION_TEST is not set to 1${NC}"
    echo "Integration tests will be skipped unless you set this variable."
    echo ""
    echo "To enable integration tests, run:"
    echo "  export GOSS_AWS_INTEGRATION_TEST=1"
    echo ""
    read -p "Do you want to enable integration tests now? (y/n) " -n 1 -r
    echo ""
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        export GOSS_AWS_INTEGRATION_TEST=1
        echo -e "${GREEN}Integration tests enabled${NC}"
    else
        echo -e "${YELLOW}Running tests without integration tests enabled (they will be skipped)${NC}"
    fi
    echo ""
fi

# Display current configuration
echo "Current configuration:"
echo "  GOSS_AWS_INTEGRATION_TEST: ${GOSS_AWS_INTEGRATION_TEST:-not set}"
echo "  AWS_REGION: ${AWS_REGION:-not set (will use SDK default)}"
echo "  AWS_PROFILE: ${AWS_PROFILE:-not set (will use SDK default)}"
echo ""

# Display test resources
echo "Test resources:"
echo "  TEST_LAMBDA_FUNCTION: ${TEST_LAMBDA_FUNCTION:-not set (Lambda tests will be skipped)}"
echo "  TEST_KMS_KEY: ${TEST_KMS_KEY:-not set (KMS tests will be skipped)}"
echo "  TEST_ECR_REPOSITORY: ${TEST_ECR_REPOSITORY:-not set (ECR tests will be skipped)}"
echo "  TEST_EVENTBRIDGE_RULE: ${TEST_EVENTBRIDGE_RULE:-not set (EventBridge tests will be skipped)}"
echo "  TEST_CLOUDWATCH_ALARM: ${TEST_CLOUDWATCH_ALARM:-not set (CloudWatch Alarm tests will be skipped)}"
echo "  TEST_CHATBOT_ARN: ${TEST_CHATBOT_ARN:-not set (Chatbot tests will be skipped)}"
echo ""

# Check if any test resources are set
if [ "$GOSS_AWS_INTEGRATION_TEST" == "1" ]; then
    if [ -z "$TEST_LAMBDA_FUNCTION" ] && \
       [ -z "$TEST_KMS_KEY" ] && \
       [ -z "$TEST_ECR_REPOSITORY" ] && \
       [ -z "$TEST_EVENTBRIDGE_RULE" ] && \
       [ -z "$TEST_CLOUDWATCH_ALARM" ] && \
       [ -z "$TEST_CHATBOT_ARN" ]; then
        echo -e "${YELLOW}Warning: No test resources are configured${NC}"
        echo "All integration tests will be skipped."
        echo ""
        echo "To configure test resources, set the environment variables listed above."
        echo "For example:"
        echo "  export TEST_LAMBDA_FUNCTION=my-test-function"
        echo "  export TEST_KMS_KEY=alias/my-test-key"
        echo ""
    fi
fi

# Parse command line arguments
TEST_FILTER=""
VERBOSE=""
while [[ $# -gt 0 ]]; do
    case $1 in
        -v|--verbose)
            VERBOSE="-v"
            shift
            ;;
        -s|--service)
            TEST_FILTER="/TestAWSIntegration/$2"
            shift 2
            ;;
        -h|--help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  -v, --verbose          Run tests in verbose mode"
            echo "  -s, --service SERVICE  Run tests for a specific service (Lambda, KMS, ECR, etc.)"
            echo "  -h, --help             Show this help message"
            echo ""
            echo "Examples:"
            echo "  $0                     # Run all integration tests"
            echo "  $0 -v                  # Run all tests in verbose mode"
            echo "  $0 -s Lambda           # Run only Lambda integration tests"
            echo "  $0 -v -s KMS           # Run only KMS tests in verbose mode"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use -h or --help for usage information"
            exit 1
            ;;
    esac
done

# Run the tests
echo -e "${GREEN}Running integration tests...${NC}"
echo ""

cd "$(dirname "$0")/.."

if go test $VERBOSE -run "TestAWSIntegration${TEST_FILTER}" ./...; then
    echo ""
    echo -e "${GREEN}=== Integration tests completed successfully ===${NC}"
    exit 0
else
    echo ""
    echo -e "${RED}=== Integration tests failed ===${NC}"
    exit 1
fi
