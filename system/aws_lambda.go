package system

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"

	util2 "github.com/goss-org/goss/util"
)

type DefAWSLambda struct {
	functionName string
	client       *lambda.Client
	system       *System
	config       util2.Config
	mu           sync.Mutex
	cached       bool
	funcConfig   *types.FunctionConfiguration
	err          error
}

func NewDefAWSLambda(ctx context.Context, functionName string, system *System, config util2.Config) AWSLambda {
	return &DefAWSLambda{
		functionName: functionName,
		system:       system,
		config:       config,
	}
}

func (d *DefAWSLambda) FunctionName() string {
	return d.functionName
}

func (d *DefAWSLambda) setup(ctx context.Context) error {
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

	// Create Lambda client
	d.client = lambda.NewFromConfig(*awsConfig)

	// Get function configuration
	input := &lambda.GetFunctionInput{
		FunctionName: &d.functionName,
	}

	output, err := d.client.GetFunction(ctx, input)
	if err != nil {
		d.err = handleAWSError(err, "AWSLambda", d.functionName)
		return d.err
	}

	d.funcConfig = output.Configuration
	return nil
}

func (d *DefAWSLambda) Exists() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		// If error is nil (resource not found), return false
		if err == nil {
			return false, nil
		}
		// For other errors, return the error
		return false, err
	}
	return d.funcConfig != nil, nil
}

func (d *DefAWSLambda) Runtime() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.funcConfig == nil || d.funcConfig.Runtime == "" {
		return "", nil
	}
	return string(d.funcConfig.Runtime), nil
}

func (d *DefAWSLambda) MemorySize() (int, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return 0, err
	}
	if d.funcConfig == nil || d.funcConfig.MemorySize == nil {
		return 0, nil
	}
	return int(*d.funcConfig.MemorySize), nil
}

func (d *DefAWSLambda) Timeout() (int, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return 0, err
	}
	if d.funcConfig == nil || d.funcConfig.Timeout == nil {
		return 0, nil
	}
	return int(*d.funcConfig.Timeout), nil
}

func (d *DefAWSLambda) Handler() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.funcConfig == nil || d.funcConfig.Handler == nil {
		return "", nil
	}
	return *d.funcConfig.Handler, nil
}

func (d *DefAWSLambda) Environment() (map[string]string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return nil, err
	}
	if d.funcConfig == nil || d.funcConfig.Environment == nil {
		return make(map[string]string), nil
	}
	return d.funcConfig.Environment.Variables, nil
}
