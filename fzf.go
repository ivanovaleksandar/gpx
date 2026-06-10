package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// isFzfAvailable checks if fzf binary exists in PATH
func isFzfAvailable() bool {
	// Allow users to disable fzf with environment variable
	if os.Getenv("GPX_IGNORE_FZF") == "1" {
		return false
	}

	_, err := exec.LookPath("fzf")
	return err == nil
}

// selectWithFzf pipes projects to fzf and returns the selected project
func selectWithFzf(projects []Project) (*Project, error) {
	// Prepare input data: display column (name + id) tab-separated from id for parsing
	var input strings.Builder
	for _, p := range projects {
		fmt.Fprintf(&input, "%-40s  %-30s\t%s\n", p.Name, p.ProjectID, p.ProjectID)
	}

	// Create fzf command with options
	cmd := exec.Command("fzf",
		"--height=50%",
		"--reverse",
		"--header=Select Google Cloud Project",
		"--delimiter=\t",
		"--with-nth=1", // Display column contains both name and project ID
	)

	// Pipe project data to fzf
	cmd.Stdin = strings.NewReader(input.String())
	cmd.Stderr = os.Stderr

	// Capture selected line
	output, err := cmd.Output()
	if err != nil {
		return nil, err // User cancelled or fzf error
	}

	// Parse selection (extract ProjectID from tab-separated line)
	parts := strings.Split(strings.TrimSpace(string(output)), "\t")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid selection format")
	}
	selectedID := parts[1]

	// Find and return the full project object
	for i := range projects {
		if projects[i].ProjectID == selectedID {
			return &projects[i], nil
		}
	}

	return nil, fmt.Errorf("selected project not found")
}
