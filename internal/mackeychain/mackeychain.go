package mackeychain

import (
	"fmt"
	"os/exec"
	"strings"
)

// SetGenericPassword stores or updates a password in the macOS login keychain (security CLI).
func SetGenericPassword(service, account, password string) error {
	deleteCmd := exec.Command("security", "delete-generic-password",
		"-s", service,
		"-a", account,
	)
	_ = deleteCmd.Run()

	cmd := exec.Command("security", "add-generic-password",
		"-s", service,
		"-a", account,
		"-w", password,
		"-U",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to save to Keychain: %v - %s", err, string(output))
	}
	return nil
}

// GetGenericPassword reads a generic password (-w prints secret only).
func GetGenericPassword(service, account string) (string, error) {
	cmd := exec.Command("security", "find-generic-password",
		"-s", service,
		"-a", account,
		"-w",
	)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("password not found in Keychain")
	}
	return strings.TrimSpace(string(output)), nil
}

// DeleteGenericPassword removes a generic password entry.
func DeleteGenericPassword(service, account string) error {
	cmd := exec.Command("security", "delete-generic-password",
		"-s", service,
		"-a", account,
	)
	_, err := cmd.CombinedOutput()
	return err
}
