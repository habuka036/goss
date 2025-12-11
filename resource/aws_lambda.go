package resource

import (
	"context"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

type AWSLambda struct {
	Title        string  `json:"title,omitempty" yaml:"title,omitempty"`
	Meta         meta    `json:"meta,omitempty" yaml:"meta,omitempty"`
	id           string  `json:"-" yaml:"-"`
	FunctionName string  `json:"function-name,omitempty" yaml:"function-name,omitempty"`
	Exists       matcher `json:"exists" yaml:"exists"`
	Runtime      matcher `json:"runtime,omitempty" yaml:"runtime,omitempty"`
	MemorySize   matcher `json:"memory-size,omitempty" yaml:"memory-size,omitempty"`
	Timeout      matcher `json:"timeout,omitempty" yaml:"timeout,omitempty"`
	Handler      matcher `json:"handler,omitempty" yaml:"handler,omitempty"`
	Environment  matcher `json:"environment,omitempty" yaml:"environment,omitempty"`
	Skip         bool    `json:"skip,omitempty" yaml:"skip,omitempty"`
}

const (
	AWSLambdaResourceKey  = "aws-lambda"
	AWSLambdaResourceName = "AWSLambda"
)

func init() {
	registerResource(AWSLambdaResourceKey, &AWSLambda{})
}

func (a *AWSLambda) ID() string {
	if a.FunctionName != "" && a.FunctionName != a.id {
		return a.id + ": " + a.FunctionName
	}
	return a.id
}

func (a *AWSLambda) SetID(id string)  { a.id = id }
func (a *AWSLambda) SetSkip()         { a.Skip = true }
func (a *AWSLambda) TypeKey() string  { return AWSLambdaResourceKey }
func (a *AWSLambda) TypeName() string { return AWSLambdaResourceName }
func (a *AWSLambda) GetTitle() string { return a.Title }
func (a *AWSLambda) GetMeta() meta    { return a.Meta }

func (a *AWSLambda) GetFunctionName() string {
	if a.FunctionName != "" {
		return a.FunctionName
	}
	return a.id
}

func (a *AWSLambda) Validate(sys *system.System) []TestResult {
	ctx := context.WithValue(context.Background(), idKey{}, a.ID())
	skip := a.Skip
	sysLambda := sys.NewAWSLambda(ctx, a.GetFunctionName(), sys, util.Config{})

	var results []TestResult
	results = append(results, ValidateValue(a, "exists", a.Exists, sysLambda.Exists, skip))
	if shouldSkip(results) {
		skip = true
	}
	if a.Runtime != nil {
		results = append(results, ValidateValue(a, "runtime", a.Runtime, sysLambda.Runtime, skip))
	}
	if a.MemorySize != nil {
		results = append(results, ValidateValue(a, "memory-size", a.MemorySize, sysLambda.MemorySize, skip))
	}
	if a.Timeout != nil {
		results = append(results, ValidateValue(a, "timeout", a.Timeout, sysLambda.Timeout, skip))
	}
	if a.Handler != nil {
		results = append(results, ValidateValue(a, "handler", a.Handler, sysLambda.Handler, skip))
	}
	if a.Environment != nil {
		results = append(results, ValidateValue(a, "environment", a.Environment, sysLambda.Environment, skip))
	}
	return results
}

func NewAWSLambda(sysLambda system.AWSLambda, config util.Config) (*AWSLambda, error) {
	functionName := sysLambda.FunctionName()
	exists, err := sysLambda.Exists()
	if err != nil {
		return nil, err
	}

	lambda := &AWSLambda{
		id:     functionName,
		Exists: exists,
	}

	if !contains(config.IgnoreList, "runtime") {
		if runtime, err := sysLambda.Runtime(); err == nil {
			lambda.Runtime = runtime
		}
	}
	if !contains(config.IgnoreList, "memory-size") {
		if memorySize, err := sysLambda.MemorySize(); err == nil {
			lambda.MemorySize = memorySize
		}
	}
	if !contains(config.IgnoreList, "timeout") {
		if timeout, err := sysLambda.Timeout(); err == nil {
			lambda.Timeout = timeout
		}
	}
	if !contains(config.IgnoreList, "handler") {
		if handler, err := sysLambda.Handler(); err == nil {
			lambda.Handler = handler
		}
	}
	if !contains(config.IgnoreList, "environment") {
		if environment, err := sysLambda.Environment(); err == nil {
			lambda.Environment = environment
		}
	}

	return lambda, nil
}
