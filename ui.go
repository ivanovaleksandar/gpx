package main

import (
	"fmt"
)

// selectProject orchestrates selection logic based on fzf availability
func selectProject(projects []Project) (*Project, error) {
	if isFzfAvailable() {
		return selectWithFzf(projects)
	}

	// Fallback: print list and return error indicating fzf is not available
	printProjectList(projects)
	return nil, fmt.Errorf("fzf not found - install fzf for interactive selection")
}

// printProjectList outputs projects in readable format
func printProjectList(projects []Project) {
	for _, p := range projects {
		fmt.Printf("%-50s %s\n", p.Name, p.ProjectID)
	}
}
