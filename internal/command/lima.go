package command

import (
	"context"
	"encoding/json"
	"fmt"
	"lima-cloud-provider/internal/config"
	"log"
	"strings"
)

type LimaApiImpl struct {
	templateDir string
}

func NewLimaAPIFromConfig(cfg *config.Lima) *LimaApiImpl {
	return &LimaApiImpl{templateDir: cfg.TemplateDir}
}

type limaInstance struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func (api *LimaApiImpl) CreateLimaVM(ctx context.Context, name string, kind string) error {
	log.Printf("Starting Lima VM: %s", name)

	template := fmt.Sprintf("%s/%s.yaml", api.templateDir, kind)

	args := []string{
		"start",
		"--name", name,
		"--tty=false",
		template,
	}
	out, err := runCommand(ctx, "limactl", args...)
	if err != nil {
		return fmt.Errorf("Lima start failed: %v: \nOutput: %s", err, out)
	}

	return nil
}

func (api *LimaApiImpl) StopLimaVM(ctx context.Context, name string) error {
	log.Printf("Stopping Lima VM: %s", name)
	out, err := runCommand(ctx, "limactl", "stop", name)
	if err != nil {
		return fmt.Errorf("Lima stop failed: %v: \nOutput: %s", err, out)
	}

	return nil
}

func (api *LimaApiImpl) DeleteLimaVM(ctx context.Context, name string) error {
	log.Printf("Deleting Lima VM: %s", name)
	out, err := runCommand(ctx, "limactl", "delete", name)
	if err != nil {
		return fmt.Errorf("Lima delete failed: %v: \nOutput: %s", err, out)
	}

	return nil
}

func (api *LimaApiImpl) ListActiveVMs(ctx context.Context) ([]string, error) {
	args := []string{"list", "--json"}
	out, err := runCommand(ctx, "limactl", args...)
	if err != nil {
		return nil, err
	}

	// Lima output is often a stream of JSON objects, one per line
	var active []string
	lines := strings.SplitSeq(strings.TrimSpace(out), "\n")
	for line := range lines {
		var instance limaInstance
		if err := json.Unmarshal([]byte(line), &instance); err == nil {
			if instance.Status == "Running" {
				active = append(active, instance.Name)
			}
		}
	}
	return active, nil
}
