package main

import (
	"fmt"
	"os"
)

func main() {
	// Get all Google Cloud projects
	projects, err := listProjects()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to list projects: %v\n", err)
		os.Exit(1)
	}

	if len(projects) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no active projects found\n")
		os.Exit(1)
	}

	// Show interactive fuzzy finder (or list if fzf not available)
	selected, err := selectProject(projects)
	if err != nil {
		// If fzf is not available, list was already printed
		// Exit cleanly without error code
		os.Exit(0)
	}

	// Set the active gcloud project
	if err := setProject(selected.ProjectID); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to set project: %v\n", err)
		os.Exit(1)
	}

	// Output shell commands to set environment variables
	fmt.Printf("export GOOGLE_CLOUD_PROJECT=\"%s\"\n", selected.ProjectID)
	fmt.Printf("export CLOUDSDK_CORE_PROJECT=\"%s\"\n", selected.ProjectID)
	fmt.Printf("export GCLOUD_PROJECT=\"%s\"\n", selected.ProjectID)
	fmt.Fprintf(os.Stderr, "✓ Switched to project: %s (%s)\n", selected.Name, selected.ProjectID)
}
