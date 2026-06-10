package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

// Project represents a Google Cloud project
type Project struct {
	ProjectID      string `json:"projectId"`
	Name           string `json:"name"`
	LifecycleState string `json:"lifecycleState"`
	ProjectNumber  string `json:"projectNumber"`
}

// listProjects retrieves all Google Cloud projects using gcloud CLI
func listProjects() ([]Project, error) {
	cmd := exec.Command("gcloud", "projects", "list", "--format=json")
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("gcloud CLI error: %s", string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("failed to execute gcloud CLI: %w", err)
	}

	var projects []Project
	if err := json.Unmarshal(output, &projects); err != nil {
		return nil, fmt.Errorf("failed to parse project list: %w", err)
	}

	// Only return active projects
	var active []Project
	for _, p := range projects {
		if p.LifecycleState == "ACTIVE" {
			active = append(active, p)
		}
	}

	return active, nil
}

// setProject sets the active Google Cloud project
func setProject(projectID string) error {
	cmd := exec.Command("gcloud", "config", "set", "project", projectID)
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("gcloud CLI error: %s", string(exitErr.Stderr))
		}
		return fmt.Errorf("failed to set project: %w", err)
	}

	return nil
}
