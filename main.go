package main

/*
special thanks to patrickfav for developing the open source apk signer and the aligner,
without him this project would have been impossible since google has removed any and all copies of their own apk signer
*/

import (
	_ "embed"
	"fmt"
	"os/exec"

	"android-apk-suite/cmd"
)

func main() {
	if !DependencyCheck() {
		fmt.Println("Error: Missing required dependencies. Please ensure you have 'javac' and either 'wget' or 'curl' installed.")
		return
	}
	cmd.Execute()
}

func DependencyCheck() bool {
	hasDownloader := false
	for _, tool := range []string{"wget", "curl"} {
		_, err := exec.Command("which", tool).Output()
		if err == nil {
			hasDownloader = true
			break
		}
	}

	_, err := exec.Command("which", "javac").Output()
	hasJavac := (err == nil)

	return hasDownloader && hasJavac
}
