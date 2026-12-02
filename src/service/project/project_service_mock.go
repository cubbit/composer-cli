package project

import "github.com/spf13/cobra"

type ProjectServiceMock struct {
	CreateFunc       func(cmd *cobra.Command, args []string) error
	ListUsersFunc    func(cmd *cobra.Command, args []string) error
	InviteUserFunc   func(cmd *cobra.Command, args []string) error
	ListPoliciesFunc func(cmd *cobra.Command, args []string) error
}

func NewProjectServiceMock() *ProjectServiceMock {
	return &ProjectServiceMock{
		CreateFunc: func(cmd *cobra.Command, args []string) error {
			return nil
		},
		ListUsersFunc: func(cmd *cobra.Command, args []string) error {
			return nil
		},
		InviteUserFunc: func(cmd *cobra.Command, args []string) error {
			return nil
		},
		ListPoliciesFunc: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
}

func (m *ProjectServiceMock) Create(cmd *cobra.Command, args []string) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(cmd, args)
	}
	return nil
}

func (m *ProjectServiceMock) ListUsers(cmd *cobra.Command, args []string) error {
	if m.ListUsersFunc != nil {
		return m.ListUsersFunc(cmd, args)
	}
	return nil
}

var _ ProjectServiceInterface = (*ProjectServiceMock)(nil)

func (m *ProjectServiceMock) InviteUser(cmd *cobra.Command, args []string) error {
	if m.InviteUserFunc != nil {
		return m.InviteUserFunc(cmd, args)
	}
	return nil
}

func (m *ProjectServiceMock) ListPolicies(cmd *cobra.Command, args []string) error {
	if m.ListPoliciesFunc != nil {
		return m.ListPoliciesFunc(cmd, args)
	}
	return nil
}
