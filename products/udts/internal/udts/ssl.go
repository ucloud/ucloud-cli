package udts

import (
	"encoding/base64"
	"fmt"
	"os"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"
)

// applySrcSSLFlags reads SSL certificate files and sets SSLSecurity on the
// source MySQLNode. If no paths are provided, it does nothing.
func applySrcSSLFlags(caFile, certFile, keyFile string, node *sourceMySQLNode) error {
	if caFile == "" && certFile == "" && keyFile == "" {
		return nil
	}
	if node.SSLSecurity == nil {
		node.SSLSecurity = &udtssdk.CreateUDTSTaskParamSourceMySQLNodeSSLSecurity{}
	}
	if caFile != "" {
		b, err := os.ReadFile(caFile)
		if err != nil {
			return fmt.Errorf("read source SSL CA file %s: %w", caFile, err)
		}
		node.SSLSecurity.SSLCA = strPtr(base64.StdEncoding.EncodeToString(b))
	}
	if certFile != "" {
		b, err := os.ReadFile(certFile)
		if err != nil {
			return fmt.Errorf("read source SSL cert file %s: %w", certFile, err)
		}
		node.SSLSecurity.SSLCert = strPtr(base64.StdEncoding.EncodeToString(b))
	}
	if keyFile != "" {
		b, err := os.ReadFile(keyFile)
		if err != nil {
			return fmt.Errorf("read source SSL key file %s: %w", keyFile, err)
		}
		node.SSLSecurity.SSLKey = strPtr(base64.StdEncoding.EncodeToString(b))
	}
	return nil
}

// applyTgtSSLFlags reads SSL certificate files and sets SSLSecurity on the
// target MySQLNode. The SDK's TargetMySQLNode lacks SSLSecurity; we accept the
// files and set them on our enriched targetMySQLNode type. If no paths are
// provided, it does nothing.
func applyTgtSSLFlags(caFile, certFile, keyFile string, node *targetMySQLNode) error {
	if caFile == "" && certFile == "" && keyFile == "" {
		return nil
	}
	if node.SSLSecurity == nil {
		node.SSLSecurity = &targetMySQLNodeSSLSecurity{}
	}
	if caFile != "" {
		b, err := os.ReadFile(caFile)
		if err != nil {
			return fmt.Errorf("read target SSL CA file %s: %w", caFile, err)
		}
		node.SSLSecurity.SSLCA = strPtr(base64.StdEncoding.EncodeToString(b))
	}
	if certFile != "" {
		b, err := os.ReadFile(certFile)
		if err != nil {
			return fmt.Errorf("read target SSL cert file %s: %w", certFile, err)
		}
		node.SSLSecurity.SSLCert = strPtr(base64.StdEncoding.EncodeToString(b))
	}
	if keyFile != "" {
		b, err := os.ReadFile(keyFile)
		if err != nil {
			return fmt.Errorf("read target SSL key file %s: %w", keyFile, err)
		}
		node.SSLSecurity.SSLKey = strPtr(base64.StdEncoding.EncodeToString(b))
	}
	return nil
}

// strPtr returns a pointer to the given string.
func strPtr(s string) *string { return &s }
