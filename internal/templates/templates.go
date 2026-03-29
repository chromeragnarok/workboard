package templates

import (
	"bytes"
	"embed"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/chromeragnarok/workboard/internal/model"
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
	TicketID     string
	Title        string
	Priority     string
	Requester    string
	Timestamp    string
	Dependencies []string
	Parent       string
}

func TicketFiles(data TicketScaffoldData) map[string][]byte {
	ticketBody := strings.Join([]string{
		"## Summary",
		"Describe the work in one short paragraph.",
		"",
		"## Acceptance Criteria",
		"- Define the first success condition.",
		"",
	}, "\n")

	return map[string][]byte{
		"ticket.md": RenderTicketMarkdown(model.TicketFrontmatter{
			ID:           data.TicketID,
			Title:        data.Title,
			Status:       "backlog",
			Priority:     data.Priority,
			CreatedAt:    data.Timestamp,
			UpdatedAt:    data.Timestamp,
			Requester:    data.Requester,
			Labels:       []string{},
			Dependencies: data.Dependencies,
			BlockedBy:    []string{},
			Parent:       data.Parent,
			Children:     []string{},
			Spec:         "spec.md",
			Plan:         "plan.md",
			Result:       "result.md",
		}, ticketBody),
		"spec.md":   []byte(markdownDocument(data.TicketID, data.Title+" spec", "Capture the implementation context and constraints.")),
		"plan.md":   []byte(markdownDocument(data.TicketID, data.Title+" plan", "List the intended implementation steps.")),
		"result.md": []byte(markdownDocument(data.TicketID, data.Title+" result", "Record the outcome, verification, and follow-up notes.")),
	}
}

func RenderTicketMarkdown(frontmatter model.TicketFrontmatter, body string) []byte {
	lines := []string{
		"---",
		"id: " + frontmatter.ID,
		"title: " + yamlString(frontmatter.Title),
		"status: " + frontmatter.Status,
		"priority: " + frontmatter.Priority,
		"created_at: " + frontmatter.CreatedAt,
		"updated_at: " + frontmatter.UpdatedAt,
		"requester: " + yamlString(frontmatter.Requester),
		"owner: " + yamlNullableString(frontmatter.Owner),
		"labels: " + yamlInlineStringList(frontmatter.Labels),
		"dependencies: " + yamlInlineStringList(frontmatter.Dependencies),
		"blocked_by: " + yamlInlineStringList(frontmatter.BlockedBy),
		"parent: " + yamlNullableString(frontmatter.Parent),
		"children: " + yamlInlineStringList(frontmatter.Children),
		"spec: " + frontmatter.Spec,
		"plan: " + frontmatter.Plan,
		"result: " + frontmatter.Result,
		"---",
	}

	if body != "" {
		lines = append(lines, "", strings.TrimSuffix(body, "\n"))
	}

	return []byte(strings.Join(lines, "\n") + "\n")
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

func yamlNullableString(value string) string {
	if strings.TrimSpace(value) == "" {
		return "null"
	}
	return yamlString(value)
}

func yamlInlineStringList(values []string) string {
	if len(values) == 0 {
		return "[]"
	}

	items := make([]string, 0, len(values))
	for _, value := range values {
		items = append(items, yamlString(value))
	}

	return "[" + strings.Join(items, ", ") + "]"
}
