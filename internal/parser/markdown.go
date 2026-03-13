package parser

import (
	"strings"

	"github.com/chromeragnarok/workboard/internal/model"
)

func ParseTicket(data []byte) (model.TicketDocument, error) {
	frontmatterData, body, err := SplitFrontmatter(data)
	if err != nil {
		return model.TicketDocument{}, err
	}

	var frontmatter model.TicketFrontmatter
	if err := UnmarshalYAMLStrict(frontmatterData, &frontmatter); err != nil {
		return model.TicketDocument{}, err
	}

	summary, acceptance := extractTicketSections(body)
	return model.TicketDocument{
		Frontmatter:        frontmatter,
		Summary:            summary,
		AcceptanceCriteria: acceptance,
	}, nil
}

func ParseMarkdownDocument(data []byte) (model.MarkdownDocument, error) {
	frontmatterData, body, err := SplitFrontmatter(data)
	if err != nil {
		return model.MarkdownDocument{}, err
	}

	var document model.MarkdownDocument
	if err := UnmarshalYAMLStrict(frontmatterData, &document); err != nil {
		return model.MarkdownDocument{}, err
	}
	document.Body = strings.TrimSpace(body)
	return document, nil
}

func extractTicketSections(body string) (string, []string) {
	var summaryLines []string
	var acceptance []string
	current := ""

	for _, line := range strings.Split(normalizeNewlines(body), "\n") {
		trimmed := strings.TrimSpace(line)
		switch trimmed {
		case "## Summary":
			current = "summary"
			continue
		case "## Acceptance Criteria":
			current = "acceptance"
			continue
		}

		if strings.HasPrefix(trimmed, "## ") {
			current = ""
			continue
		}

		switch current {
		case "summary":
			if trimmed != "" {
				summaryLines = append(summaryLines, trimmed)
			}
		case "acceptance":
			if trimmed != "" {
				acceptance = append(acceptance, trimmed)
			}
		}
	}

	return strings.Join(summaryLines, "\n"), acceptance
}
