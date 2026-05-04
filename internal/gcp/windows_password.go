package gcp

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"google.golang.org/api/compute/v1"
	"google.golang.org/api/option"
)

type windowsKeyMetadata struct {
	ExpireOn string `json:"expireOn"`
	Exponent string `json:"exponent"`
	Modulus  string `json:"modulus"`
	UserName string `json:"userName"`
}

type windowsPasswordResponse struct {
	Modulus           string `json:"modulus"`
	UserName          string `json:"userName"`
	PasswordFound     bool   `json:"passwordFound"`
	EncryptedPassword string `json:"encryptedPassword"`
	ErrorMessage      string `json:"errorMessage,omitempty"`
}

// NormalizeInstanceZone returns the short zone name (e.g. us-central1-a) from a zones/... path or plain zone.
func NormalizeInstanceZone(zone string) string {
	if strings.Contains(zone, "/") {
		parts := strings.Split(zone, "/")
		return parts[len(parts)-1]
	}
	return zone
}

// ResetWindowsPasswordViaGuestAgent sets GCE instance windows-keys metadata and reads the encrypted
// password from serial port 4, matching the previous app behavior and error strings.
func ResetWindowsPasswordViaGuestAgent(ctx context.Context, ts oauth2.TokenSource, projectID, zone, instanceName, username string) (password string, err error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", fmt.Errorf("Failed to generate RSA key: %v", err)
	}

	svc, err := compute.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return "", fmt.Errorf("Failed to create compute service: %v", err)
	}

	zoneName := NormalizeInstanceZone(zone)

	instance, err := svc.Instances.Get(projectID, zoneName, instanceName).Do()
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "403") || strings.Contains(errMsg, "forbidden") {
			return "", fmt.Errorf("Permission denied. Ensure you have compute.instances.setMetadata permission.")
		}
		return "", fmt.Errorf("Failed to get instance: %v", err)
	}

	expireTime := time.Now().Add(5 * time.Minute).UTC().Format(time.RFC3339)
	modulus := base64.StdEncoding.EncodeToString(privateKey.PublicKey.N.Bytes())
	exponent := base64.StdEncoding.EncodeToString(big.NewInt(int64(privateKey.PublicKey.E)).Bytes())

	keyMeta := windowsKeyMetadata{
		ExpireOn: expireTime,
		Exponent: exponent,
		Modulus:  modulus,
		UserName: username,
	}

	keyMetaJSON, err := json.Marshal(keyMeta)
	if err != nil {
		return "", fmt.Errorf("Failed to marshal key metadata: %v", err)
	}

	metadata := instance.Metadata
	if metadata == nil {
		metadata = &compute.Metadata{}
	}

	found := false
	for i, item := range metadata.Items {
		if item.Key == "windows-keys" {
			metadata.Items[i].Value = strPtr(string(keyMetaJSON))
			found = true
			break
		}
	}
	if !found {
		metadata.Items = append(metadata.Items, &compute.MetadataItems{
			Key:   "windows-keys",
			Value: strPtr(string(keyMetaJSON)),
		})
	}

	_, err = svc.Instances.SetMetadata(projectID, zoneName, instanceName, metadata).Do()
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "403") || strings.Contains(errMsg, "forbidden") {
			return "", fmt.Errorf("Permission denied. Ensure you have compute.instances.setMetadata permission.")
		}
		return "", fmt.Errorf("Failed to set metadata: %v", err)
	}

	return pollWindowsPasswordFromSerial(ctx, svc, projectID, zoneName, instanceName, privateKey, modulus)
}

func strPtr(s string) *string { return &s }

func pollWindowsPasswordFromSerial(ctx context.Context, svc *compute.Service, projectID, zone, instance string, privateKey *rsa.PrivateKey, expectedModulus string) (string, error) {
	timeout := 90 * time.Second
	interval := 2 * time.Second
	maxInterval := 5 * time.Second
	startTime := time.Now()

	jsonPattern := regexp.MustCompile(`\{[^{}]*"encryptedPassword"[^{}]*\}`)

	for time.Since(startTime) < timeout {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		output, err := svc.Instances.GetSerialPortOutput(projectID, zone, instance).Port(4).Do()
		if err != nil {
			time.Sleep(interval)
			continue
		}

		matches := jsonPattern.FindAllString(output.Contents, -1)
		for _, match := range matches {
			var resp windowsPasswordResponse
			if err := json.Unmarshal([]byte(match), &resp); err != nil {
				continue
			}
			if resp.Modulus == expectedModulus && resp.EncryptedPassword != "" {
				plain, err := decryptWindowsPasswordOAEP(resp.EncryptedPassword, privateKey)
				if err != nil {
					return "", fmt.Errorf("failed to decrypt password: %v", err)
				}
				return plain, nil
			}
			if resp.Modulus == expectedModulus && resp.ErrorMessage != "" {
				return "", fmt.Errorf("guest agent error: %s", resp.ErrorMessage)
			}
		}

		time.Sleep(interval)
		if interval < maxInterval {
			interval += time.Second
		}
	}

	return "", fmt.Errorf("timeout waiting for Windows guest agent response. Ensure the VM is running and has the guest agent installed.")
}

func decryptWindowsPasswordOAEP(encryptedBase64 string, privateKey *rsa.PrivateKey) (string, error) {
	encrypted, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return "", fmt.Errorf("failed to decode encrypted password: %v", err)
	}
	decrypted, err := rsa.DecryptOAEP(sha1.New(), rand.Reader, privateKey, encrypted, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %v", err)
	}
	return string(decrypted), nil
}
