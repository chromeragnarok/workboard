package validate

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chromeragnarok/workboard/internal/fsstore"
	"github.com/chromeragnarok/workboard/internal/model"
	"github.com/chromeragnarok/workboard/internal/parser"
)

type Problem struct {
	Path    string
	Message string
}

type validator struct {
	root               string
	problems           []Problem
	project            model.ProjectConfig
	statuses           map[string]struct{}
	priorities         map[string]struct{}
	seenAgentIDs       map[string]string
	seenTicketID       map[string]string
	ticketDependencies map[string][]string
	ticketParents      map[string]string
	ticketChildren     map[string][]string
}

func Root(root string) ([]Problem, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	v := &validator{
		root:               absRoot,
		statuses:           make(map[string]struct{}),
		priorities:         make(map[string]struct{}),
		seenAgentIDs:       make(map[string]string),
		seenTicketID:       make(map[string]string),
		ticketDependencies: make(map[string][]string),
		ticketParents:      make(map[string]string),
		ticketChildren:     make(map[string][]string),
	}

	v.validateProject()
	v.validateAgents()
	v.validateTickets()
	v.validateTicketDependencies()
	v.validateTicketParents()

	sort.Slice(v.problems, func(i, j int) bool {
		if v.problems[i].Path == v.problems[j].Path {
			return v.problems[i].Message < v.problems[j].Message
		}
		return v.problems[i].Path < v.problems[j].Path
	})

	return v.problems, nil
}

func (v *validator) validateProject() {
	data, relPath, ok := v.readCanonicalFile("project.yaml")
	if !ok {
		return
	}

	if err := parser.UnmarshalYAMLStrict(data, &v.project); err != nil {
		v.add(relPath, err.Error())
		return
	}

	if v.project.Version <= 0 {
		v.add(relPath, "version must be greater than 0")
	}
	if strings.TrimSpace(v.project.ProjectID) == "" {
		v.add(relPath, "project_id is required")
	}

	for _, status := range v.project.Statuses {
		if strings.TrimSpace(status) == "" {
			v.add(relPath, "statuses must not contain empty values")
			continue
		}
		v.statuses[status] = struct{}{}
	}
	if len(v.statuses) == 0 {
		v.add(relPath, "statuses must include at least one value")
	}

	for _, priority := range v.project.Priorities {
		if strings.TrimSpace(priority) == "" {
			v.add(relPath, "priorities must not contain empty values")
			continue
		}
		v.priorities[priority] = struct{}{}
	}
	if len(v.priorities) == 0 {
		v.add(relPath, "priorities must include at least one value")
	}
}

func (v *validator) validateAgents() {
	paths, err := fsstore.ListYAMLFiles(v.root, "agents")
	if err != nil {
		v.add("agents", err.Error())
		return
	}

	for _, relPath := range paths {
		data, ok := v.readFile(relPath)
		if !ok {
			continue
		}

		var agent model.Agent
		if err := parser.UnmarshalYAMLStrict(data, &agent); err != nil {
			v.add(relPath, err.Error())
			continue
		}

		if agent.Version <= 0 {
			v.add(relPath, "version must be greater than 0")
		}
		if strings.TrimSpace(agent.ID) == "" {
			v.add(relPath, "id is required")
		} else if firstPath, exists := v.seenAgentIDs[agent.ID]; exists {
			_ = firstPath
			v.add(relPath, fmt.Sprintf("duplicate agent id %q", agent.ID))
		} else {
			v.seenAgentIDs[agent.ID] = relPath
		}
		if strings.TrimSpace(agent.Name) == "" {
			v.add(relPath, "name is required")
		}
		if strings.TrimSpace(agent.Type) == "" {
			v.add(relPath, "type is required")
		}
	}
}

func (v *validator) validateTickets() {
	ticketDirs, err := fsstore.ListTicketDirs(v.root)
	if err != nil {
		v.add("tickets", err.Error())
		return
	}

	for _, ticketDir := range ticketDirs {
		v.validateTicketDir(ticketDir)
	}
}

func (v *validator) validateTicketDir(ticketDir string) {
	ticketPath := filepath.Join(ticketDir, "ticket.md")
	ticketData, ok := v.readFile(ticketPath)
	if !ok {
		return
	}

	ticket, err := parser.ParseTicket(ticketData)
	if err != nil {
		v.add(ticketPath, err.Error())
		return
	}

	v.validateTicketFrontmatter(ticketPath, ticket.Frontmatter)

	expectedDocs := []struct {
		fieldName string
		refValue  string
		fileName  string
	}{
		{fieldName: "spec", refValue: ticket.Frontmatter.Spec, fileName: "spec.md"},
		{fieldName: "plan", refValue: ticket.Frontmatter.Plan, fileName: "plan.md"},
		{fieldName: "result", refValue: ticket.Frontmatter.Result, fileName: "result.md"},
	}

	for _, doc := range expectedDocs {
		normalized, err := normalizeTicketRef(doc.refValue)
		if err != nil {
			v.add(ticketPath, fmt.Sprintf("%s must be a relative path inside the ticket directory", doc.fieldName))
			continue
		}
		if normalized != doc.fileName {
			if _, err := os.Stat(filepath.Join(v.root, ticketDir, normalized)); errors.Is(err, os.ErrNotExist) {
				v.add(ticketPath, fmt.Sprintf("referenced %s file %q does not exist", doc.fieldName, normalized))
			} else {
				v.add(ticketPath, fmt.Sprintf("%s must reference %q", doc.fieldName, doc.fileName))
			}
		}
	}

	v.validateLinkedMarkdown(filepath.Join(ticketDir, "spec.md"), ticket.Frontmatter.ID)
	v.validateLinkedMarkdown(filepath.Join(ticketDir, "plan.md"), ticket.Frontmatter.ID)
	v.validateLinkedMarkdown(filepath.Join(ticketDir, "result.md"), ticket.Frontmatter.ID)
	v.validateClaims(ticketDir, ticket.Frontmatter.ID)
	v.validateEvents(ticketDir, ticket.Frontmatter.ID)
}

func (v *validator) validateTicketFrontmatter(relPath string, frontmatter model.TicketFrontmatter) {
	if strings.TrimSpace(frontmatter.ID) == "" {
		v.add(relPath, "id is required")
	} else if _, exists := v.seenTicketID[frontmatter.ID]; exists {
		v.add(relPath, fmt.Sprintf("duplicate ticket id %q", frontmatter.ID))
	} else {
		v.seenTicketID[frontmatter.ID] = relPath
		v.ticketDependencies[frontmatter.ID] = model.NormalizeDependencies(frontmatter.Dependencies)
		v.ticketParents[frontmatter.ID] = strings.TrimSpace(frontmatter.Parent)
		v.ticketChildren[frontmatter.ID] = model.NormalizeChildren(frontmatter.Children)
	}

	if strings.TrimSpace(frontmatter.Title) == "" {
		v.add(relPath, "title is required")
	}
	if strings.TrimSpace(frontmatter.Status) == "" {
		v.add(relPath, "status is required")
	} else if _, ok := v.statuses[frontmatter.Status]; len(v.statuses) > 0 && !ok {
		v.add(relPath, fmt.Sprintf("unknown status %q", frontmatter.Status))
	}
	if strings.TrimSpace(frontmatter.Priority) == "" {
		v.add(relPath, "priority is required")
	} else if _, ok := v.priorities[frontmatter.Priority]; len(v.priorities) > 0 && !ok {
		v.add(relPath, fmt.Sprintf("unknown priority %q", frontmatter.Priority))
	}
	if strings.TrimSpace(frontmatter.Requester) == "" {
		v.add(relPath, "requester is required")
	}
	for _, dependency := range frontmatter.Dependencies {
		if strings.TrimSpace(dependency) == "" {
			v.add(relPath, "dependencies must not contain empty values")
			break
		}
	}
	for _, childID := range frontmatter.Children {
		if strings.TrimSpace(childID) == "" {
			v.add(relPath, "children must not contain empty values")
			break
		}
	}
	if _, err := parser.ParseUTCTimestamp(frontmatter.CreatedAt); err != nil {
		v.add(relPath, fmt.Sprintf("created_at %s", err.Error()))
	}
	if _, err := parser.ParseUTCTimestamp(frontmatter.UpdatedAt); err != nil {
		v.add(relPath, fmt.Sprintf("updated_at %s", err.Error()))
	}
	if strings.TrimSpace(frontmatter.Spec) == "" {
		v.add(relPath, "spec is required")
	}
	if strings.TrimSpace(frontmatter.Plan) == "" {
		v.add(relPath, "plan is required")
	}
	if strings.TrimSpace(frontmatter.Result) == "" {
		v.add(relPath, "result is required")
	}
}

func (v *validator) validateTicketDependencies() {
	for ticketID, dependencies := range v.ticketDependencies {
		relPath, ok := v.seenTicketID[ticketID]
		if !ok {
			continue
		}

		for _, dependency := range dependencies {
			if _, exists := v.seenTicketID[dependency]; !exists {
				v.add(relPath, fmt.Sprintf("dependency ticket %q does not exist", dependency))
			}
		}
	}

	for _, ticketID := range model.TicketsInDependencyCycles(v.ticketDependencies) {
		if relPath, ok := v.seenTicketID[ticketID]; ok {
			v.add(relPath, "dependency cycle detected")
		}
	}
}

func (v *validator) validateTicketParents() {
	expectedChildren := make(map[string][]string, len(v.ticketParents))

	for ticketID, parentTicketID := range v.ticketParents {
		relPath, ok := v.seenTicketID[ticketID]
		if !ok || parentTicketID == "" {
			continue
		}

		if _, exists := v.seenTicketID[parentTicketID]; !exists {
			v.add(relPath, fmt.Sprintf("parent ticket %q does not exist", parentTicketID))
			continue
		}

		expectedChildren[parentTicketID] = append(expectedChildren[parentTicketID], ticketID)
	}

	for _, ticketID := range model.TicketsInParentCycles(v.ticketParents) {
		if relPath, ok := v.seenTicketID[ticketID]; ok {
			v.add(relPath, "parent cycle detected")
		}
	}

	for ticketID, relPath := range v.seenTicketID {
		wantChildren := model.NormalizeChildren(expectedChildren[ticketID])
		gotChildren := model.NormalizeChildren(v.ticketChildren[ticketID])
		if !stringSlicesEqual(gotChildren, wantChildren) {
			v.add(relPath, "children must mirror canonical child parent links")
		}
	}
}

func (v *validator) validateLinkedMarkdown(relPath string, ticketID string) {
	data, ok := v.readFile(relPath)
	if !ok {
		return
	}

	document, err := parser.ParseMarkdownDocument(data)
	if err != nil {
		v.add(relPath, err.Error())
		return
	}

	if strings.TrimSpace(document.TicketID) == "" {
		v.add(relPath, "ticket_id is required")
	} else if document.TicketID != ticketID {
		v.add(relPath, fmt.Sprintf("ticket_id %q does not match ticket %q", document.TicketID, ticketID))
	}

	if strings.TrimSpace(document.Title) == "" {
		v.add(relPath, "title is required")
	}
}

func stringSlicesEqual(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for idx := range left {
		if left[idx] != right[idx] {
			return false
		}
	}
	return true
}

func (v *validator) validateClaims(ticketDir string, ticketID string) {
	paths, err := fsstore.ListYAMLFiles(v.root, filepath.Join(ticketDir, "claims"))
	if err != nil {
		v.add(filepath.Join(ticketDir, "claims"), err.Error())
		return
	}

	for _, relPath := range paths {
		data, ok := v.readFile(relPath)
		if !ok {
			continue
		}

		var claim model.Claim
		if err := parser.UnmarshalYAMLStrict(data, &claim); err != nil {
			v.add(relPath, err.Error())
			continue
		}

		if claim.Version <= 0 {
			v.add(relPath, "version must be greater than 0")
		}
		if strings.TrimSpace(claim.ClaimID) == "" {
			v.add(relPath, "claim_id is required")
		}
		if claim.TicketID != ticketID {
			v.add(relPath, fmt.Sprintf("ticket_id %q does not match ticket %q", claim.TicketID, ticketID))
		}
		if strings.TrimSpace(claim.ActorID) == "" {
			v.add(relPath, "actor_id is required")
		}
		if strings.TrimSpace(claim.ActorType) == "" {
			v.add(relPath, "actor_type is required")
		}
		if _, err := parser.ParseUTCTimestamp(claim.AcquiredAt); err != nil {
			v.add(relPath, fmt.Sprintf("acquired_at %s", err.Error()))
		}
		if _, err := parser.ParseUTCTimestamp(claim.ExpiresAt); err != nil {
			v.add(relPath, fmt.Sprintf("expires_at %s", err.Error()))
		}
		if len(claim.Intent) == 0 {
			v.add(relPath, "intent must include at least one value")
		}
		if strings.TrimSpace(claim.Status) == "" {
			v.add(relPath, "status is required")
		}
	}
}

func (v *validator) validateEvents(ticketDir string, ticketID string) {
	paths, err := fsstore.ListYAMLFiles(v.root, filepath.Join(ticketDir, "events"))
	if err != nil {
		v.add(filepath.Join(ticketDir, "events"), err.Error())
		return
	}

	for _, relPath := range paths {
		data, ok := v.readFile(relPath)
		if !ok {
			continue
		}

		var event model.Event
		if err := parser.UnmarshalYAMLStrict(data, &event); err != nil {
			v.add(relPath, err.Error())
			continue
		}

		if event.Version <= 0 {
			v.add(relPath, "version must be greater than 0")
		}
		if strings.TrimSpace(event.EventID) == "" {
			v.add(relPath, "event_id is required")
		}
		if event.TicketID != ticketID {
			v.add(relPath, fmt.Sprintf("ticket_id %q does not match ticket %q", event.TicketID, ticketID))
		}
		if _, err := parser.ParseUTCTimestamp(event.Timestamp); err != nil {
			v.add(relPath, fmt.Sprintf("timestamp %s", err.Error()))
		}
		if strings.TrimSpace(event.Actor.ID) == "" {
			v.add(relPath, "actor.id is required")
		}
		if strings.TrimSpace(event.Actor.Type) == "" {
			v.add(relPath, "actor.type is required")
		}
		if strings.TrimSpace(event.Kind) == "" {
			v.add(relPath, "kind is required")
		}
		if strings.TrimSpace(event.Summary) == "" {
			v.add(relPath, "summary is required")
		}
	}
}

func (v *validator) readCanonicalFile(relPath string) ([]byte, string, bool) {
	data, ok := v.readFile(relPath)
	return data, relPath, ok
}

func (v *validator) readFile(relPath string) ([]byte, bool) {
	data, err := os.ReadFile(filepath.Join(v.root, relPath))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			v.add(relPath, "file does not exist")
			return nil, false
		}
		v.add(relPath, err.Error())
		return nil, false
	}
	return data, true
}

func (v *validator) add(relPath string, message string) {
	v.problems = append(v.problems, Problem{
		Path:    filepath.Clean(relPath),
		Message: message,
	})
}

func normalizeTicketRef(ref string) (string, error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return "", fmt.Errorf("empty")
	}

	normalized := strings.ReplaceAll(trimmed, "\\", "/")
	if strings.HasPrefix(normalized, "/") {
		return "", fmt.Errorf("absolute")
	}

	cleaned := path.Clean(normalized)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("outside ticket")
	}

	return filepath.FromSlash(cleaned), nil
}
