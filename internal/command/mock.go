package command

import "context"

////////////////////////////////////////////////////////////////////////////////////////////////////
// Ansible Mocks
////////////////////////////////////////////////////////////////////////////////////////////////////

type MockAnsibleApi struct{}

// RunAnsiblePlaybook implements AnsibleAPI.
func (m *MockAnsibleApi) RunAnsiblePlaybook(ctx context.Context, hostname string) error {
	panic("unimplemented")
}

var _ AnsibleAPI = (*MockAnsibleApi)(nil)

////////////////////////////////////////////////////////////////////////////////////////////////////
// Lima Mocks
////////////////////////////////////////////////////////////////////////////////////////////////////

type MockLimaApi struct{}

// CreateLimaVM implements LimaAPI.
func (m *MockLimaApi) CreateLimaVM(ctx context.Context, name string, kind string) error {
	panic("unimplemented")
}

// DeleteLimaVM implements LimaAPI.
func (m *MockLimaApi) DeleteLimaVM(ctx context.Context, name string) error {
	panic("unimplemented")
}

// ListActiveVMs implements LimaAPI.
func (m *MockLimaApi) ListActiveVMs(ctx context.Context) ([]string, error) {
	panic("unimplemented")
}

// StopLimaVM implements LimaAPI.
func (m *MockLimaApi) StopLimaVM(ctx context.Context, name string) error {
	panic("unimplemented")
}

var _ LimaAPI = (*MockLimaApi)(nil)
