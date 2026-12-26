package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

const (
	defaultCfgFile   = "pusher.cfg"
	pushoverURL      = "https://api.pushover.net/1/messages.json"
	maxMessageSize   = 1024             // pushover accepts max 1024 chars
	requestTimeout   = 10 * time.Second // TODO move this to config
	maxResponseBytes = 65536            // cap response body
)

type config struct {
	Notify map[string]recipient `toml:"Notify"`
}

type recipient struct {
	Token string `toml:"token"`
	User  string `toml:"user"`
}

type pushoverResponse struct {
	Status int      `json:"status"`
	Errors []string `json:"errors"`
}

func main() {
	cfgPath, message := defaultCfgFile, ""

	usage := func(err error) {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		fmt.Fprintln(os.Stderr, "Usage: pusher [config] <message>")
		os.Exit(2)
	}

	switch args := os.Args[1:]; len(args) {
	case 1:
		message = args[0]
	case 2:
		cfgPath, message = args[0], args[1]
	default:
		usage(nil)
	}

	if strings.TrimSpace(message) == "" {
		usage(errors.New("message cannot be empty"))
	}
	// count runes instead of bytes to match pushover's character limit
	if n := utf8.RuneCountInString(message); n > maxMessageSize {
		usage(fmt.Errorf("message is too long (%d > %d)", n, maxMessageSize))
	}

	cfg, err := loadConfig(cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(cfg.Notify) == 0 {
		fmt.Fprintf(os.Stderr, "no recipients defined in %s\n", cfgPath)
		os.Exit(1)
	}

	client := &http.Client{Timeout: requestTimeout}
	failed := 0

	for name, r := range cfg.Notify {
		if err := send(client, r, message); err != nil {
			log.Printf("recipient %q: %v", name, err)
			failed++
		}
	}
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "%d of %d notifications failed\n", failed, len(cfg.Notify))
		os.Exit(1)
	}
}

func loadConfig(path string) (*config, error) {
	var cfg config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, fmt.Errorf("loading config %q: %w", path, err)
	}
	return &cfg, nil
}

// send posts one message to one recipient and returns an error describing a failure
// it never closes a nil body and it closes the body on every return path because defer
// is scoped to this function not the loop
func send(client *http.Client, r recipient, message string) error {
	if r.Token == "" || r.User == "" {
		return errors.New("token and user must both be set")
	}

	form := url.Values{}
	form.Set("token", r.Token)
	form.Set("user", r.User)
	form.Set("message", message)

	resp, err := client.PostForm(pushoverURL, form)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close() // fixed: scoped to this call so it hits on each req

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	// Pushover returns 4xx for bad tokens and users
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var pr pushoverResponse
	if err := json.Unmarshal(body, &pr); err != nil {
		return fmt.Errorf("unexpected response body: %w", err)
	}
	if pr.Status != 1 {
		return fmt.Errorf("pushover rejected message: %s", strings.Join(pr.Errors, "; "))
	}
	return nil
}
