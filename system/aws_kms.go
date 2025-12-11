package system

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"

	util2 "github.com/goss-org/goss/util"
)

type DefAWSKMS struct {
	keyID       string
	client      *kms.Client
	system      *System
	config      util2.Config
	mu          sync.Mutex
	cached      bool
	keyMetadata *types.KeyMetadata
	rotation    *bool
	err         error
}

func NewDefAWSKMS(ctx context.Context, keyID string, system *System, config util2.Config) AWSKMS {
	return &DefAWSKMS{
		keyID:  keyID,
		system: system,
		config: config,
	}
}

func (d *DefAWSKMS) KeyID() string {
	return d.keyID
}

func (d *DefAWSKMS) setup(ctx context.Context) error {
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

	// Create KMS client
	d.client = kms.NewFromConfig(*awsConfig)

	// Get key metadata
	describeInput := &kms.DescribeKeyInput{
		KeyId: &d.keyID,
	}

	describeOutput, err := d.client.DescribeKey(ctx, describeInput)
	if err != nil {
		d.err = handleAWSError(err, "AWSKMS", d.keyID)
		return d.err
	}

	d.keyMetadata = describeOutput.KeyMetadata

	// Get key rotation status
	rotationInput := &kms.GetKeyRotationStatusInput{
		KeyId: &d.keyID,
	}

	rotationOutput, err := d.client.GetKeyRotationStatus(ctx, rotationInput)
	if err != nil {
		// Rotation status might not be available for all key types
		// Don't treat this as a fatal error
		d.rotation = nil
	} else {
		d.rotation = &rotationOutput.KeyRotationEnabled
	}

	return nil
}

func (d *DefAWSKMS) Exists() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		// For errors, return the error
		return false, err
	}
	return d.keyMetadata != nil, nil
}

func (d *DefAWSKMS) KeyState() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.keyMetadata == nil || d.keyMetadata.KeyState == "" {
		return "", nil
	}
	return string(d.keyMetadata.KeyState), nil
}

func (d *DefAWSKMS) KeyUsage() (string, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return "", err
	}
	if d.keyMetadata == nil || d.keyMetadata.KeyUsage == "" {
		return "", nil
	}
	return string(d.keyMetadata.KeyUsage), nil
}

func (d *DefAWSKMS) Enabled() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return false, err
	}
	if d.keyMetadata == nil {
		return false, nil
	}
	return d.keyMetadata.Enabled, nil
}

func (d *DefAWSKMS) RotationEnabled() (bool, error) {
	ctx := context.Background()
	if err := d.setup(ctx); err != nil {
		return false, err
	}
	if d.rotation == nil {
		return false, nil
	}
	return *d.rotation, nil
}
