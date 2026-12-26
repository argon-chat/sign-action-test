package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// checkForUpdate tells the user when a newer release exists. It only reads public release metadata from GitHub
// and never downloads or runs anything. Set HELLO_NO_UPDATE_CHECK=1 to turn it off.
func checkForUpdate() {
	if os.Getenv("HELLO_NO_UPDATE_CHECK") != "" {
		return
	}
	client := http.Client{Timeout: 3 * time.Second}
	response, err := client.Get("https://api.github.com/repos/argon-chat/sign-action-test/releases/latest")
	if err != nil {
		return
	}
	defer response.Body.Close()
	var release struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if json.NewDecoder(response.Body).Decode(&release) != nil || release.TagName == "" || release.TagName == "v"+version {
		return
	}
	fmt.Printf("A newer version (%s) is available: %s\n", release.TagName, release.HTMLURL)
}
