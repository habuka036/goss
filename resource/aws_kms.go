package resource

import (
	"context"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

type AWSKMS struct {
	Title           string  `json:"title,omitempty" yaml:"title,omitempty"`
	Meta            meta    `json:"meta,omitempty" yaml:"meta,omitempty"`
	id              string  `json:"-" yaml:"-"`
	KeyID           string  `json:"key-id,omitempty" yaml:"key-id,omitempty"`
	Exists          matcher `json:"exists" yaml:"exists"`
	KeyState        matcher `json:"key-state,omitempty" yaml:"key-state,omitempty"`
	KeyUsage        matcher `json:"key-usage,omitempty" yaml:"key-usage,omitempty"`
	Enabled         matcher `json:"enabled,omitempty" yaml:"enabled,omitempty"`
	RotationEnabled matcher `json:"rotation-enabled,omitempty" yaml:"rotation-enabled,omitempty"`
	Skip            bool    `json:"skip,omitempty" yaml:"skip,omitempty"`
}

const (
	AWSKMSResourceKey  = "aws-kms"
	AWSKMSResourceName = "AWSKMS"
)

func init() {
	registerResource(AWSKMSResourceKey, &AWSKMS{})
}

func (a *AWSKMS) ID() string {
	if a.KeyID != "" && a.KeyID != a.id {
		return a.id + ": " + a.KeyID
	}
	return a.id
}

func (a *AWSKMS) SetID(id string)  { a.id = id }
func (a *AWSKMS) SetSkip()         { a.Skip = true }
func (a *AWSKMS) TypeKey() string  { return AWSKMSResourceKey }
func (a *AWSKMS) TypeName() string { return AWSKMSResourceName }
func (a *AWSKMS) GetTitle() string { return a.Title }
func (a *AWSKMS) GetMeta() meta    { return a.Meta }

func (a *AWSKMS) GetKeyID() string {
	if a.KeyID != "" {
		return a.KeyID
	}
	return a.id
}

func (a *AWSKMS) Validate(sys *system.System) []TestResult {
	ctx := context.WithValue(context.Background(), idKey{}, a.ID())
	skip := a.Skip
	sysKMS := sys.NewAWSKMS(ctx, a.GetKeyID(), sys, util.Config{})

	var results []TestResult
	results = append(results, ValidateValue(a, "exists", a.Exists, sysKMS.Exists, skip))
	if shouldSkip(results) {
		skip = true
	}
	if a.KeyState != nil {
		results = append(results, ValidateValue(a, "key-state", a.KeyState, sysKMS.KeyState, skip))
	}
	if a.KeyUsage != nil {
		results = append(results, ValidateValue(a, "key-usage", a.KeyUsage, sysKMS.KeyUsage, skip))
	}
	if a.Enabled != nil {
		results = append(results, ValidateValue(a, "enabled", a.Enabled, sysKMS.Enabled, skip))
	}
	if a.RotationEnabled != nil {
		results = append(results, ValidateValue(a, "rotation-enabled", a.RotationEnabled, sysKMS.RotationEnabled, skip))
	}
	return results
}

func NewAWSKMS(sysKMS system.AWSKMS, config util.Config) (*AWSKMS, error) {
	keyID := sysKMS.KeyID()
	exists, err := sysKMS.Exists()
	if err != nil {
		return nil, err
	}

	kms := &AWSKMS{
		id:     keyID,
		Exists: exists,
	}

	if !contains(config.IgnoreList, "key-state") {
		if keyState, err := sysKMS.KeyState(); err == nil {
			kms.KeyState = keyState
		}
	}
	if !contains(config.IgnoreList, "key-usage") {
		if keyUsage, err := sysKMS.KeyUsage(); err == nil {
			kms.KeyUsage = keyUsage
		}
	}
	if !contains(config.IgnoreList, "enabled") {
		if enabled, err := sysKMS.Enabled(); err == nil {
			kms.Enabled = enabled
		}
	}
	if !contains(config.IgnoreList, "rotation-enabled") {
		if rotationEnabled, err := sysKMS.RotationEnabled(); err == nil {
			kms.RotationEnabled = rotationEnabled
		}
	}

	return kms, nil
}
