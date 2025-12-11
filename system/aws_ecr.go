package system

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/ecr"
	"github.com/aws/aws-sdk-go-v2/service/ecr/types"

	util2 "github.com/goss-org/goss/util"
)

type DefAWSECR struct {
	repositoryName string
	client         *ecr.Client
	system         *System
	config         util2.Config
	mu             sync.Mutex
	cached         bool
	repository     *types.Repository
	imageCount     int
	err            error
}

func NewDefAWSECR(ctx context.Context, repositoryName string, system *System, config util2.Config) AWSECR {
	return &DefAWSECR{
		repositoryName: repositoryName,
		system:         system,
		config:         config,
	}
}

func (d *DefAWSECR) RepositoryName() string {
	return d.repositoryName
}

func (d *DefAWSECR) setup(ctx context.Context) error {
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

	// Create ECR client
	d.client = ecr.NewFromConfig(*awsConfig)

	// Describe repository
	describeInput := &ecr.DescribeRepositoriesInput{
		RepositoryNames: []string{d.repositoryName},
	}

	describeOutput, err := d.client.DescribeRepositories(ctx, describeInput)
	if err != nil {
		d.err = handleAWSError(err, "AWSECR", d.repositoryName)
		return d.err
	}

	if len(describeOutput.Repositories) > 0 {
		d.repository = &describeOutput.Repositories[0]
	}

	// Get image count
	listInput := &ecr.ListImagesInput{
		RepositoryName: &d.repositoryName,
	}

	listOutput, err := d.client.ListImages(ctx, listInput)
	if err != nil {
		// Don't treat this as a fatal error
		d.imageCount = 0
	} else {
		d.imageCount = len(listOutput.ImageIds)
	}

	return nil
}

func (d *DefAWSECR) Exists() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		// For errors, return the error
		return false, err
	}
	return d.repository != nil, nil
}

func (d *DefAWSECR) ScanOnPush() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return false, err
	}
	if d.repository == nil || d.repository.ImageScanningConfiguration == nil {
		return false, nil
	}
	return d.repository.ImageScanningConfiguration.ScanOnPush, nil
}

func (d *DefAWSECR) ImageTagMutability() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.repository == nil || d.repository.ImageTagMutability == "" {
		return "", nil
	}
	return string(d.repository.ImageTagMutability), nil
}

func (d *DefAWSECR) ImageCount() (int, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return 0, err
	}
	return d.imageCount, nil
}
