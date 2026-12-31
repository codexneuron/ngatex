package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/pkg/client"
)

var testAdminURL string

// getAdminClient returns an HTTP client and the base URL of the admin API.
func getAdminClient() (*http.Client, string, error) {
	if testAdminURL != "" {
		return &http.Client{}, testAdminURL, nil
	}

	// First, try to get the config path from global flags or default.
	cfgPath, _ := rootCmd.Flags().GetString("config")
	if cfgPath == "" {
		cfgPath = "config.yaml"
	}

	var adminHost string = "127.0.0.1"
	var adminPort int = 8081 // Default: 8080 + 1

	// Attempt to load the configuration file.
	cfgMgr, err := config.NewManager(cfgPath)
	if err == nil {
		cfg := cfgMgr.Get()
		if cfg.Server.Host != "" && cfg.Server.Host != "0.0.0.0" {
			adminHost = cfg.Server.Host
		}
		adminPort = cfg.Server.Port + 1
	}

	baseURL := fmt.Sprintf("http://%s:%d/api/v1", adminHost, adminPort)
	client := &http.Client{}

	return client, baseURL, nil
}

// getSDKClient returns an initialized pkg/client.Client.
func getSDKClient() (*client.Client, error) {
	if testAdminURL != "" {
		return client.New(testAdminURL), nil
	}
	_, baseURL, err := getAdminClient()
	if err != nil {
		return nil, err
	}
	return client.New(baseURL), nil
}

// apiGet performs a GET request to the admin API.
func apiGet(path string, out interface{}) error {
	client, baseURL, err := getAdminClient()
	if err != nil {
		return err
	}

	resp, err := client.Get(baseURL + path)
	if err != nil {
		return fmt.Errorf("failed to connect to admin API: %w (is the NGateX server running?)", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("admin API returned status %d: %s", resp.StatusCode, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(out)
}

// apiPost performs a POST request to the admin API.
func apiPost(path string, body interface{}, out interface{}) error {
	client, baseURL, err := getAdminClient()
	if err != nil {
		return err
	}

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	resp, err := client.Post(baseURL+path, "application/json", bodyReader)
	if err != nil {
		return fmt.Errorf("failed to connect to admin API: %w (is the NGateX server running?)", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("admin API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	if out != nil && resp.StatusCode != http.StatusNoContent {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// apiPut performs a PUT request to the admin API.
func apiPut(path string, body interface{}, out interface{}) error {
	client, baseURL, err := getAdminClient()
	if err != nil {
		return err
	}

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(http.MethodPut, baseURL+path, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to admin API: %w (is the NGateX server running?)", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("admin API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	if out != nil && resp.StatusCode != http.StatusNoContent {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// apiDelete performs a DELETE request to the admin API.
func apiDelete(path string) error {
	client, baseURL, err := getAdminClient()
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodDelete, baseURL+path, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to admin API: %w (is the NGateX server running?)", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("admin API returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// printJSON prints the interface formatted as JSON to stdout.
func printJSON(v interface{}) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting JSON: %v\n", err)
		return
	}
	fmt.Println(string(b))
}
