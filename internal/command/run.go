package command

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
)

func runCommand(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}

	cmd.Stderr = cmd.Stdout

	if err := cmd.Start(); err != nil {
		return "", err
	}

	result := ""
	scanner := bufio.NewScanner(stdout)
	go func() {
		for scanner.Scan() {
			line := scanner.Text()

			fmt.Printf("[%s] %s\n", name, line)
			result += line + "\n"
		}
	}()

	err = cmd.Wait()
	return result, err
}
