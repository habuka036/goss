package resource

import (
	"context"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

type AWSECR struct {
	Title              string  `json:"title,omitempty" yaml:"title,omitempty"`
	Meta               meta    `json:"meta,omitempty" yaml:"meta,omitempty"`
	id                 string  `json:"-" yaml:"-"`
	RepositoryName     string  `json:"repository-name,omitempty" yaml:"repository-name,omitempty"`
	Exists             matcher `json:"exists" yaml:"exists"`
	ScanOnPush         matcher `json:"scan-on-push,omitempty" yaml:"scan-on-push,omitempty"`
	ImageTagMutability matcher `json:"image-tag-mutability,omitempty" yaml:"image-tag-mutability,omitempty"`
	ImageCount         matcher `json:"image-count,omitempty" yaml:"image-count,omitempty"`
	Skip               bool    `json:"skip,omitempty" yaml:"skip,omitempty"`
}

const (
	AWSECRResourceKey  = "aws-ecr"
	AWSECRResourceName = "AWSECR"
)

func init() {
	registerResource(AWSECRResourceKey, &AWSECR{})
}

func (a *AWSECR) ID() string {
	if a.RepositoryName != "" && a.RepositoryName != a.id {
		return a.id + ": " + a.RepositoryName
	}
	return a.id
}

func (a *AWSECR) SetID(id string)  { a.id = id }
func (a *AWSECR) SetSkip()         { a.Skip = true }
func (a *AWSECR) TypeKey() string  { return AWSECRResourceKey }
func (a *AWSECR) TypeName() string { return AWSECRResourceName }
func (a *AWSECR) GetTitle() string { return a.Title }
func (a *AWSECR) GetMeta() meta    { return a.Meta }

func (a *AWSECR) GetRepositoryName() string {
	if a.RepositoryName != "" {
		return a.RepositoryName
	}
	return a.id
}

func (a *AWSECR) Validate(sys *system.System) []TestResult {
	ctx := context.WithValue(context.Background(), idKey{}, a.ID())
	skip := a.Skip
	sysECR := sys.NewAWSECR(ctx, a.GetRepositoryName(), sys, util.Config{})

	var results []TestResult
	results = append(results, ValidateValue(a, "exists", a.Exists, sysECR.Exists, skip))
	if shouldSkip(results) {
		skip = true
	}
	if a.ScanOnPush != nil {
		results = append(results, ValidateValue(a, "scan-on-push", a.ScanOnPush, sysECR.ScanOnPush, skip))
	}
	if a.ImageTagMutability != nil {
		results = append(results, ValidateValue(a, "image-tag-mutability", a.ImageTagMutability, sysECR.ImageTagMutability, skip))
	}
	if a.ImageCount != nil {
		results = append(results, ValidateValue(a, "image-count", a.ImageCount, sysECR.ImageCount, skip))
	}
	return results
}

func NewAWSECR(sysECR system.AWSECR, config util.Config) (*AWSECR, error) {
	repositoryName := sysECR.RepositoryName()
	exists, err := sysECR.Exists()
	if err != nil {
		return nil, err
	}

	ecr := &AWSECR{
		id:     repositoryName,
		Exists: exists,
	}

	if !contains(config.IgnoreList, "scan-on-push") {
		if scanOnPush, err := sysECR.ScanOnPush(); err == nil {
			ecr.ScanOnPush = scanOnPush
		}
	}
	if !contains(config.IgnoreList, "image-tag-mutability") {
		if imageTagMutability, err := sysECR.ImageTagMutability(); err == nil {
			ecr.ImageTagMutability = imageTagMutability
		}
	}
	if !contains(config.IgnoreList, "image-count") {
		if imageCount, err := sysECR.ImageCount(); err == nil {
			ecr.ImageCount = imageCount
		}
	}

	return ecr, nil
}
