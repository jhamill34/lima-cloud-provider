package lima

import (
	"context"
	"fmt"
	"lima-cloud-provider/internal/command"
	"lima-cloud-provider/internal/config"
	"log"
	"time"
)

type LimaControl struct {
	limaApi        *command.LimaApiImpl
	ansibleApi     *command.AnsibleApiImpl
	availablePools []config.LimaPool
}

func NewLimaControl(
	limaApi *command.LimaApiImpl,
	ansibleApi *command.AnsibleApiImpl,
	availablePools []config.LimaPool,
) *LimaControl {
	return &LimaControl{
		limaApi:        limaApi,
		ansibleApi:     ansibleApi,
		availablePools: availablePools,
	}
}

type LimaCreateRequest struct {
	Name string
}

func (l *LimaControl) Pools(ctx context.Context) []config.LimaPool {
	return l.availablePools
}

func (l *LimaControl) Create(ctx context.Context, req *LimaCreateRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	err := l.limaApi.CreateLimaVM(ctx, req.Name, "worker")
	if err != nil {
		log.Printf("Error: %v", err)
		return err
	}

	hostname := fmt.Sprintf("lima-%s.internal", req.Name)
	err = l.ansibleApi.RunAnsiblePlaybook(ctx, hostname)
	if err != nil {
		log.Printf("Error: %v", err)
		return err
	}

	return nil
}

type LimaDeleteRequest struct {
	Name string
}

func (l *LimaControl) Delete(ctx context.Context, req *LimaDeleteRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	err := l.limaApi.StopLimaVM(ctx, req.Name)
	if err != nil {
		log.Printf("Error: %v", err)
		return err
	}

	err = l.limaApi.DeleteLimaVM(ctx, req.Name)
	if err != nil {
		log.Printf("Error: %v", err)
		return err
	}

	return nil
}

type LimaListResponse struct {
	Nodes []string
}

func (l *LimaControl) List(ctx context.Context) (*LimaListResponse, error) {
	nodes, err := l.limaApi.ListActiveVMs(ctx)
	if err != nil {
		return nil, err
	}

	return &LimaListResponse{Nodes: nodes}, nil
}
