package command

import (
	"context"
	"fmt"
	"lima-cloud-provider/internal/config"
	"log"
	"os"
	"time"
)

type AnsibleApiImpl struct {
	sshArgs   string
	playbook  string
	joinToken string
}

func NewAnsibleAPIFromConfig(cfg *config.Ansible) *AnsibleApiImpl {
	return &AnsibleApiImpl{
		sshArgs:   fmt.Sprintf("-F %s", cfg.SshConfig),
		playbook:  cfg.PlaybookFile,
		joinToken: loadJoinToken(cfg.JoinTokenFile),
	}
}

func loadJoinToken(file string) string {
	data, err := os.ReadFile(file)
	if err != nil {
		log.Fatalf("failed to load join token: %v", err)
	}

	return string(data)
}

func (api *AnsibleApiImpl) RunAnsiblePlaybook(ctx context.Context, hostname string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	log.Printf("Calling Ansible Playbook on %s", hostname)

	args := []string{
		"-i", fmt.Sprintf("%s,", hostname),
		"--ssh-common-args", api.sshArgs,
		"-e", fmt.Sprintf("target_host=%s", hostname),
		"-e", fmt.Sprintf("join_token=%s", api.joinToken),
		api.playbook,
	}
	out, err := runCommand(ctx, "ansible-playbook", args...)
	if err != nil {
		return fmt.Errorf("Error: Ansible Playbook failed: %v: \nOutput: %s", err, out)
	}

	return nil
}
