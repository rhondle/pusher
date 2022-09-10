package main

import (
	"os"
	"log"
	"fmt"
	"net/http"
	"net/url"

	"github.com/BurntSushi/toml"
)

var (
	configFile string = "pusher.cfg"
	message string
)


type config struct {
	Token	string
	User	string
}

func main() {
	argc := len(os.Args)

	if argc == 3 {		// with config
		configFile = os.Args[1]
		message = os.Args[2]
	} else if argc == 2 {	// without config
		message = os.Args[1]
	} else {
		fmt.Fprintln(os.Stderr, "Usage: pusher [config] <message>")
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
	values.Set("message", message)

	resp, err := http.PostForm("https://api.pushover.net/1/messages.json", values)
	if err != nil {
		log.Println(err)
	}

	defer resp.Body.Close()
}

