package main

import (
	"os"
	"log"
	"fmt"
	"net/http"
	"net/url"

	"github.com/BurntSushi/toml"
)

const configFile = "pusher.cfg"

type config struct {
	Token	string
	User	string
}

func main() {
        if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Must specify message")
		os.Exit(1)
        }

	if _, err := os.Stat(configFile); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cfg := config {}
	_, err := toml.DecodeFile(configFile, &cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	values := url.Values{}
	values.Set("token", cfg.Token)
	values.Set("user", cfg.User)
	values.Set("message", os.Args[1])

	resp, err := http.PostForm("https://api.pushover.net/1/messages.json", values)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
}
