package templates

import (
	"bytes"
	"embed"
	"fmt"
	"path/filepath"
	"strings"
)

//go:embed assets/*
var assets embed.FS

var scaffoldTemplateNames = []string{
	"ticket.md",
	"spec.md",
	"plan.md",
	"result.md",
	"agent.yaml",
}

func ScaffoldFiles(projectID string) (map[string][]byte, error) {
	projectTemplate, err := assets.ReadFile("assets/project.yaml")
	if err != nil {
		return nil, fmt.Errorf("read project template: %w", err)
	}

	files := map[string][]byte{
		"project.yaml": bytes.ReplaceAll(projectTemplate, []byte("{{PROJECT_ID}}"), []byte(projectID)),
	}

	for _, name := range scaffoldTemplateNames {
		data, err := assets.ReadFile("assets/" + name)
		if err != nil {
			return nil, fmt.Errorf("read %s template: %w", name, err)
		}
		files[filepath.Join("templates", name)] = data
	}

	return files, nil
}

type TicketScaffoldData struct {
	TicketID  string
	Title     string
	Priority  string
	Requester string
	Timestamp string
}

func TicketFiles(data TicketScaffoldData) map[string][]byte {
	return map[string][]byte{
		"ticket.md": []byte(strings.Join([]string{
			"---",
			"id: " + data.TicketID,
			"title: " + yamlString(data.Title),
			"status: backlog",
			"priority: " + data.Priority,
			"created_at: " + data.Timestamp,
			"updated_at: " + data.Timestamp,
			"requester: " + yamlString(data.Requester),
			"owner: null",
			"labels: []",
			"dependencies: []",
			"blocked_by: []",
			"parent: null",
			"children: []",
			"spec: spec.md",
			"plan: plan.md",
			"result: result.md",
			"---",
			"",
			"## Summary",
			"Describe the work in one short paragraph.",
			"",
			"## Acceptance Criteria",
			"- Define the first success condition.",
			"",
		}, "\n")),
		"spec.md":   []byte(markdownDocument(data.TicketID, data.Title+" spec", "Capture the implementation context and constraints.")),
		"plan.md":   []byte(markdownDocument(data.TicketID, data.Title+" plan", "List the intended implementation steps.")),
		"result.md": []byte(markdownDocument(data.TicketID, data.Title+" result", "Record the outcome, verification, and follow-up notes.")),
	}
}

func markdownDocument(ticketID string, title string, summary string) string {
	return strings.Join([]string{
		"---",
		"ticket_id: " + ticketID,
		"title: " + yamlString(title),
		"---",
		"",
		"## Summary",
		summary,
		"",
	}, "\n")
}

func yamlString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
