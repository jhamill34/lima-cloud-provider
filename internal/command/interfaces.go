package command

import "context"

type AnsibleAPI interface {
	RunAnsiblePlaybook(ctx context.Context, hostname string) error
}

type LimaAPI interface {
	CreateLimaVM(ctx context.Context, name string, kind string) error
	StopLimaVM(ctx context.Context, name string) error
	DeleteLimaVM(ctx context.Context, name string) error
	ListActiveVMs(ctx context.Context) ([]string, error)
}
