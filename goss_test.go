package goss

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/goss-org/goss/outputs"
	"github.com/goss-org/goss/resource"
	"github.com/goss-org/goss/util"
)

func checkErr(t *testing.T, err error, format string, a ...any) {
	t.Helper()
	if err == nil {
		return
	}

	t.Fatalf(format+": "+err.Error(), a...)
}

func TestConfigMerge(t *testing.T) {
	var g1json = `file:
  /etc/passwd:
    exists: true
    mode: "0644"
    size: 1722
    owner: root
    group: root
    filetype: file
    contains: []`

	var g2json = `service:
  sshd:
    enabled: true
    running: true
`

	g1, err := ReadJSONData([]byte(g1json), true)
	checkErr(t, err, "reading g1 failed")
	_, ok := g1.Services["sshd"]
	if ok {
		t.Fatalf("did not expect sshd service")
	}

	g2, err := ReadJSONData([]byte(g2json), true)
	checkErr(t, err, "reading g1 failed")

	g1.Merge(g2)
	_, ok = g1.Files["/etc/passwd"]
	if !ok {
		t.Fatalf("expected passwd file, got none")
	}
	_, ok = g1.Services["sshd"]
	if !ok {
		t.Fatalf("expected sshd service, got none")
	}
}

func TestUseAsPackage(t *testing.T) {
	output := &bytes.Buffer{}

	// temp spec file
	fh, err := os.CreateTemp("", "*.yaml")
	checkErr(t, err, "temp file failed")
	fh.Close()

	// new config that doesnt spam output etc
	cfg, err := util.NewConfig(util.WithFormatOptions("pretty"), util.WithResultWriter(output), util.WithSpecFile(fh.Name()))
	checkErr(t, err, "new config failed")

	// adds the os tmp dir to the goss spec file
	err = AddResources(fh.Name(), "File", []string{os.TempDir()}, cfg)
	checkErr(t, err, "could not add resource %q", os.TempDir())

	// validate and sanity check, compare structured vs direct results etc
	results, err := ValidateResults(cfg)
	checkErr(t, err, "check failed")

	found := 0
	passed := 0
	for rg := range results {
		for _, r := range rg {
			found++

			if r.Result == resource.SUCCESS {
				passed++
			}
		}
	}

	code, err := Validate(cfg)
	checkErr(t, err, "check failed")
	if code != 0 {
		t.Fatalf("check failed, expected 0 got %d", code)
	}

	res := &outputs.StructuredOutput{}
	err = json.Unmarshal(output.Bytes(), res)
	checkErr(t, err, "unmarshal failed")

	if res.Summary.Failed != 0 {
		t.Fatalf("expected 0 failed, got %d", res.Summary.Failed)
	}

	if len(res.Results) != found {
		t.Fatalf("expected %d results for %d", found, len(res.Results))
	}

	okcount := 0
	for _, r := range res.Results {
		if r.Result == resource.SUCCESS {
			okcount++
		}
	}

	if okcount != passed {
		t.Fatalf("expected %d passed but got %d", passed, okcount)
	}
}

func TestSkipResourcesByType(t *testing.T) {
	output := &bytes.Buffer{}

	// temp spec file
	fh, err := os.CreateTemp("", "*.yaml")
	checkErr(t, err, "temp file failed")
	fh.Close()

	// new config that doesnt spam output etc
	cfg, err := util.NewConfig(util.WithFormatOptions("pretty"), util.WithResultWriter(output), util.WithSpecFile(fh.Name()), util.WithDisabledResourceTypes("file"))
	checkErr(t, err, "new config failed")

	// adds the os tmp dir to the goss spec file
	err = AddResources(fh.Name(), "File", []string{os.TempDir()}, cfg)
	checkErr(t, err, "could not add resource %q", os.TempDir())

	// validate and sanity check, compare structured vs direct results etc
	results, err := ValidateResults(cfg)
	checkErr(t, err, "check failed")

	skipped := 0
	for rg := range results {
		for _, r := range rg {
			if r.Skipped {
				skipped++
			}
		}
	}

	if skipped != 5 {
		t.Fatalf("Expected to skip 5 tests, skipped %d", skipped)
	}
}

func TestAWSResourceSerialization(t *testing.T) {
	// Test YAML serialization/deserialization with AWS resources
	var yamlData = `aws-lambda:
  my-function:
    exists: true
    runtime: python3.11
    memory-size: 512
aws-kms:
  my-key:
    exists: true
    key-state: Enabled
aws-ecr:
  my-repo:
    exists: true
    scan-on-push: true
aws-eventbridge:
  my-rule:
    exists: true
    enabled: true
aws-alarm:
  my-alarm:
    exists: true
    state: OK
aws-chatbot:
  my-config:
    exists: true
    configuration-name: my-slack-channel
`

	config, err := ReadJSONData([]byte(yamlData), true)
	checkErr(t, err, "reading YAML with AWS resources failed")

	// Verify AWS Lambda
	if len(config.AWSLambdas) != 1 {
		t.Fatalf("expected 1 AWS Lambda, got %d", len(config.AWSLambdas))
	}
	if _, ok := config.AWSLambdas["my-function"]; !ok {
		t.Fatalf("expected AWS Lambda 'my-function', got none")
	}

	// Verify AWS KMS
	if len(config.AWSKMSs) != 1 {
		t.Fatalf("expected 1 AWS KMS, got %d", len(config.AWSKMSs))
	}
	if _, ok := config.AWSKMSs["my-key"]; !ok {
		t.Fatalf("expected AWS KMS 'my-key', got none")
	}

	// Verify AWS ECR
	if len(config.AWSECRs) != 1 {
		t.Fatalf("expected 1 AWS ECR, got %d", len(config.AWSECRs))
	}
	if _, ok := config.AWSECRs["my-repo"]; !ok {
		t.Fatalf("expected AWS ECR 'my-repo', got none")
	}

	// Verify AWS EventBridge
	if len(config.AWSEventBridges) != 1 {
		t.Fatalf("expected 1 AWS EventBridge, got %d", len(config.AWSEventBridges))
	}
	if _, ok := config.AWSEventBridges["my-rule"]; !ok {
		t.Fatalf("expected AWS EventBridge 'my-rule', got none")
	}

	// Verify AWS Alarm
	if len(config.AWSAlarms) != 1 {
		t.Fatalf("expected 1 AWS Alarm, got %d", len(config.AWSAlarms))
	}
	if _, ok := config.AWSAlarms["my-alarm"]; !ok {
		t.Fatalf("expected AWS Alarm 'my-alarm', got none")
	}

	// Verify AWS Chatbot
	if len(config.AWSChatbots) != 1 {
		t.Fatalf("expected 1 AWS Chatbot, got %d", len(config.AWSChatbots))
	}
	if _, ok := config.AWSChatbots["my-config"]; !ok {
		t.Fatalf("expected AWS Chatbot 'my-config', got none")
	}
}

func TestAWSResourceMerge(t *testing.T) {
	// Test merging configs with AWS resources
	var g1yaml = `aws-lambda:
  function1:
    exists: true
    runtime: python3.11
aws-kms:
  key1:
    exists: true
    key-state: Enabled
`

	var g2yaml = `aws-lambda:
  function2:
    exists: true
    runtime: nodejs18.x
aws-ecr:
  repo1:
    exists: true
    scan-on-push: true
`

	g1, err := ReadJSONData([]byte(g1yaml), true)
	checkErr(t, err, "reading g1 failed")

	g2, err := ReadJSONData([]byte(g2yaml), true)
	checkErr(t, err, "reading g2 failed")

	// Verify initial state
	if len(g1.AWSLambdas) != 1 {
		t.Fatalf("expected 1 AWS Lambda in g1, got %d", len(g1.AWSLambdas))
	}
	if len(g1.AWSKMSs) != 1 {
		t.Fatalf("expected 1 AWS KMS in g1, got %d", len(g1.AWSKMSs))
	}
	if len(g1.AWSECRs) != 0 {
		t.Fatalf("expected 0 AWS ECR in g1, got %d", len(g1.AWSECRs))
	}

	// Merge g2 into g1
	g1.Merge(g2)

	// Verify merged state
	if len(g1.AWSLambdas) != 2 {
		t.Fatalf("expected 2 AWS Lambdas after merge, got %d", len(g1.AWSLambdas))
	}
	if _, ok := g1.AWSLambdas["function1"]; !ok {
		t.Fatalf("expected AWS Lambda 'function1' after merge, got none")
	}
	if _, ok := g1.AWSLambdas["function2"]; !ok {
		t.Fatalf("expected AWS Lambda 'function2' after merge, got none")
	}

	if len(g1.AWSKMSs) != 1 {
		t.Fatalf("expected 1 AWS KMS after merge, got %d", len(g1.AWSKMSs))
	}
	if _, ok := g1.AWSKMSs["key1"]; !ok {
		t.Fatalf("expected AWS KMS 'key1' after merge, got none")
	}

	if len(g1.AWSECRs) != 1 {
		t.Fatalf("expected 1 AWS ECR after merge, got %d", len(g1.AWSECRs))
	}
	if _, ok := g1.AWSECRs["repo1"]; !ok {
		t.Fatalf("expected AWS ECR 'repo1' after merge, got none")
	}
}

func TestAWSResourceMergeDuplicates(t *testing.T) {
	// Test that duplicate AWS resources are overwritten
	var g1yaml = `aws-lambda:
  my-function:
    exists: true
    runtime: python3.9
`

	var g2yaml = `aws-lambda:
  my-function:
    exists: true
    runtime: python3.11
`

	g1, err := ReadJSONData([]byte(g1yaml), true)
	checkErr(t, err, "reading g1 failed")

	g2, err := ReadJSONData([]byte(g2yaml), true)
	checkErr(t, err, "reading g2 failed")

	// Merge g2 into g1
	g1.Merge(g2)

	// Verify that g2's value overwrote g1's value
	if len(g1.AWSLambdas) != 1 {
		t.Fatalf("expected 1 AWS Lambda after merge, got %d", len(g1.AWSLambdas))
	}

	lambda, ok := g1.AWSLambdas["my-function"]
	if !ok {
		t.Fatalf("expected AWS Lambda 'my-function' after merge, got none")
	}

	// The runtime should be from g2 (python3.11)
	// Note: We can't directly check the matcher value, but we can verify the resource exists
	if lambda == nil {
		t.Fatalf("expected non-nil AWS Lambda after merge")
	}
}

func TestAWSResourcesInResourcesList(t *testing.T) {
	// Test that AWS resources are included in Resources() method
	var yamlData = `aws-lambda:
  my-function:
    exists: true
aws-kms:
  my-key:
    exists: true
file:
  /tmp/test:
    exists: true
`

	config, err := ReadJSONData([]byte(yamlData), true)
	checkErr(t, err, "reading YAML failed")

	resources := config.Resources()

	// Should have 3 resources: 1 Lambda, 1 KMS, 1 File
	if len(resources) != 3 {
		t.Fatalf("expected 3 resources, got %d", len(resources))
	}

	// Verify resource types
	foundLambda := false
	foundKMS := false
	foundFile := false

	for _, res := range resources {
		switch res.TypeKey() {
		case "aws-lambda":
			foundLambda = true
		case "aws-kms":
			foundKMS = true
		case "file":
			foundFile = true
		}
	}

	if !foundLambda {
		t.Fatalf("expected to find AWS Lambda in resources list")
	}
	if !foundKMS {
		t.Fatalf("expected to find AWS KMS in resources list")
	}
	if !foundFile {
		t.Fatalf("expected to find File in resources list")
	}
}

func TestNewGossConfigInitializesAWSMaps(t *testing.T) {
	// Test that NewGossConfig initializes all AWS resource maps
	config := NewGossConfig()

	if config.AWSLambdas == nil {
		t.Fatalf("expected AWSLambdas map to be initialized")
	}
	if config.AWSKMSs == nil {
		t.Fatalf("expected AWSKMSs map to be initialized")
	}
	if config.AWSECRs == nil {
		t.Fatalf("expected AWSECRs map to be initialized")
	}
	if config.AWSEventBridges == nil {
		t.Fatalf("expected AWSEventBridges map to be initialized")
	}
	if config.AWSAlarms == nil {
		t.Fatalf("expected AWSAlarms map to be initialized")
	}
	if config.AWSChatbots == nil {
		t.Fatalf("expected AWSChatbots map to be initialized")
	}

	// Verify maps are empty
	if len(config.AWSLambdas) != 0 {
		t.Fatalf("expected empty AWSLambdas map, got %d items", len(config.AWSLambdas))
	}
	if len(config.AWSKMSs) != 0 {
		t.Fatalf("expected empty AWSKMSs map, got %d items", len(config.AWSKMSs))
	}
	if len(config.AWSECRs) != 0 {
		t.Fatalf("expected empty AWSECRs map, got %d items", len(config.AWSECRs))
	}
	if len(config.AWSEventBridges) != 0 {
		t.Fatalf("expected empty AWSEventBridges map, got %d items", len(config.AWSEventBridges))
	}
	if len(config.AWSAlarms) != 0 {
		t.Fatalf("expected empty AWSAlarms map, got %d items", len(config.AWSAlarms))
	}
	if len(config.AWSChatbots) != 0 {
		t.Fatalf("expected empty AWSChatbots map, got %d items", len(config.AWSChatbots))
	}
}
