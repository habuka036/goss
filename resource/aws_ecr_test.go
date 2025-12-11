package resource

import (
	"context"
	"testing"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
)

// mockAWSECR is a mock implementation of system.AWSECR for testing
type mockAWSECR struct {
	repositoryName     string
	exists             bool
	scanOnPush         bool
	imageTagMutability string
	imageCount         int
	err                error
}

func (m *mockAWSECR) RepositoryName() string              { return m.repositoryName }
func (m *mockAWSECR) Exists() (bool, error)               { return m.exists, m.err }
func (m *mockAWSECR) ScanOnPush() (bool, error)           { return m.scanOnPush, m.err }
func (m *mockAWSECR) ImageTagMutability() (string, error) { return m.imageTagMutability, m.err }
func (m *mockAWSECR) ImageCount() (int, error)            { return m.imageCount, m.err }

func TestNewAWSECR(t *testing.T) {
	tests := []struct {
		name    string
		mock    *mockAWSECR
		config  util.Config
		wantErr bool
	}{
		{
			name: "successful creation with all properties",
			mock: &mockAWSECR{
				repositoryName:     "test-repository",
				exists:             true,
				scanOnPush:         true,
				imageTagMutability: "IMMUTABLE",
				imageCount:         10,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "successful creation with non-existent repository",
			mock: &mockAWSECR{
				repositoryName: "non-existent-repo",
				exists:         false,
			},
			config:  util.Config{},
			wantErr: false,
		},
		{
			name: "successful creation with ignore list",
			mock: &mockAWSECR{
				repositoryName:     "test-repository",
				exists:             true,
				scanOnPush:         false,
				imageTagMutability: "MUTABLE",
				imageCount:         5,
			},
			config: util.Config{
				IgnoreList: []string{"scan-on-push", "image-count"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewAWSECR(tt.mock, tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAWSECR() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got == nil {
				t.Error("NewAWSECR() returned nil")
				return
			}
			if got.id != tt.mock.repositoryName {
				t.Errorf("NewAWSECR() id = %v, want %v", got.id, tt.mock.repositoryName)
			}
		})
	}
}

func TestAWSECR_Validate(t *testing.T) {
	tests := []struct {
		name     string
		ecr      *AWSECR
		mock     *mockAWSECR
		wantPass bool
	}{
		{
			name: "all properties match",
			ecr: &AWSECR{
				id:                 "test-repository",
				Exists:             true,
				ScanOnPush:         true,
				ImageTagMutability: "IMMUTABLE",
				ImageCount:         10,
			},
			mock: &mockAWSECR{
				repositoryName:     "test-repository",
				exists:             true,
				scanOnPush:         true,
				imageTagMutability: "IMMUTABLE",
				imageCount:         10,
			},
			wantPass: true,
		},
		{
			name: "exists mismatch",
			ecr: &AWSECR{
				id:     "test-repository",
				Exists: true,
			},
			mock: &mockAWSECR{
				repositoryName: "test-repository",
				exists:         false,
			},
			wantPass: false,
		},
		{
			name: "scan on push mismatch",
			ecr: &AWSECR{
				id:         "test-repository",
				Exists:     true,
				ScanOnPush: true,
			},
			mock: &mockAWSECR{
				repositoryName: "test-repository",
				exists:         true,
				scanOnPush:     false,
			},
			wantPass: false,
		},
		{
			name: "image tag mutability mismatch",
			ecr: &AWSECR{
				id:                 "test-repository",
				Exists:             true,
				ImageTagMutability: "IMMUTABLE",
			},
			mock: &mockAWSECR{
				repositoryName:     "test-repository",
				exists:             true,
				imageTagMutability: "MUTABLE",
			},
			wantPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sys := &system.System{
				NewAWSECR: func(ctx context.Context, repo string, s *system.System, config util.Config) system.AWSECR {
					return tt.mock
				},
			}

			results := tt.ecr.Validate(sys)
			if len(results) == 0 {
				t.Error("Validate() returned no results")
				return
			}

			allPassed := true
			for _, result := range results {
				if result.Result != SUCCESS {
					allPassed = false
					break
				}
			}

			if allPassed != tt.wantPass {
				t.Errorf("Validate() allPassed = %v, want %v", allPassed, tt.wantPass)
			}
		})
	}
}

func TestAWSECR_ID(t *testing.T) {
	tests := []struct {
		name string
		ecr  *AWSECR
		want string
	}{
		{
			name: "id only",
			ecr: &AWSECR{
				id: "test-repository",
			},
			want: "test-repository",
		},
		{
			name: "id and RepositoryName same",
			ecr: &AWSECR{
				id:             "test-repository",
				RepositoryName: "test-repository",
			},
			want: "test-repository",
		},
		{
			name: "id and RepositoryName different",
			ecr: &AWSECR{
				id:             "my-repo",
				RepositoryName: "my-app/my-repo",
			},
			want: "my-repo: my-app/my-repo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ecr.ID(); got != tt.want {
				t.Errorf("AWSECR.ID() = %v, want %v", got, tt.want)
			}
		})
	}
}
