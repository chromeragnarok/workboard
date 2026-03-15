package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/chromeragnarok/workboard/internal/fsstore"
	"github.com/chromeragnarok/workboard/internal/parser"
	"github.com/chromeragnarok/workboard/internal/validate"
)

type doctorFinding struct {
	severity   string
	scope      string
	message    string
	suggestion string
}

type doctorReport struct {
	findings []doctorFinding
}

func runDoctor(root string, stdout io.Writer, stderr io.Writer) (int, error) {
	_ = stderr

	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return 1, err
	}

	report, err := buildDoctorReport(absRoot, root)
	if err != nil {
		return 1, err
	}

	if len(report.findings) == 0 {
		fmt.Fprintln(stdout, "doctor ok")
		return 0, nil
	}

	fmt.Fprintf(stdout, "doctor found %d issue(s)\n", len(report.findings))
	for _, finding := range report.findings {
		fmt.Fprintf(stdout, "%s [%s] %s\n", finding.severity, finding.scope, finding.message)
	}

	suggestions := make([]string, 0, len(report.findings))
	seenSuggestions := make(map[string]struct{}, len(report.findings))
	for _, finding := range report.findings {
		if finding.suggestion == "" {
			continue
		}
		if _, seen := seenSuggestions[finding.suggestion]; seen {
			continue
		}
		seenSuggestions[finding.suggestion] = struct{}{}
		suggestions = append(suggestions, finding.suggestion)
	}
	sort.Strings(suggestions)
	if len(suggestions) > 0 {
		fmt.Fprintln(stdout, "Suggested next steps:")
		for _, suggestion := range suggestions {
			fmt.Fprintf(stdout, "- %s\n", suggestion)
		}
	}

	return 1, nil
}

func buildDoctorReport(absRoot string, displayRoot string) (doctorReport, error) {
	findings := make([]doctorFinding, 0)

	problems, err := validate.Root(absRoot)
	if err != nil {
		return doctorReport{}, err
	}
	for _, problem := range problems {
		findings = append(findings, doctorFinding{
			severity:   "error",
			scope:      problem.Path,
			message:    problem.Message,
			suggestion: fmt.Sprintf("workboard validate %s", displayRoot),
		})
	}
	if len(findings) > 0 {
		sortDoctorFindings(findings)
		return doctorReport{findings: findings}, nil
	}

	now := time.Now().UTC()
	board, err := projectBoard(absRoot, now)
	if err != nil {
		return doctorReport{}, err
	}

	claimFindings, err := collectClaimHealthFindings(absRoot, board, now)
	if err != nil {
		return doctorReport{}, err
	}
	findings = append(findings, claimFindings...)

	findings, err = appendDerivedStateFindings(findings, absRoot, board, displayRoot)
	if err != nil {
		return doctorReport{}, err
	}

	sortDoctorFindings(findings)
	return doctorReport{findings: findings}, nil
}

func collectClaimHealthFindings(absRoot string, board *projectedBoard, now time.Time) ([]doctorFinding, error) {
	findings := make([]doctorFinding, 0)

	for _, ticket := range board.tickets {
		if !ticket.Contested {
			continue
		}

		findings = append(findings, doctorFinding{
			severity:   "error",
			scope:      ticket.ID,
			message:    "contested active implementation claims",
			suggestion: fmt.Sprintf("inspect %s", filepath.Join("tickets", ticket.ID, "claims")),
		})
	}

	ticketDirs, err := fsstore.ListTicketDirs(absRoot)
	if err != nil {
		return nil, err
	}
	for _, ticketDir := range ticketDirs {
		ticketID := filepath.Base(ticketDir)
		records, err := fsstore.ListClaims(absRoot, ticketID)
		if err != nil {
			return nil, err
		}
		for _, record := range records {
			if strings.TrimSpace(record.Claim.Status) != "active" {
				continue
			}

			expiresAt, err := parser.ParseUTCTimestamp(record.Claim.ExpiresAt)
			if err != nil {
				return nil, fmt.Errorf("parse claim %s expires_at: %w", record.Claim.ClaimID, err)
			}
			if expiresAt.After(now) {
				continue
			}

			findings = append(findings, doctorFinding{
				severity:   "warning",
				scope:      ticketID,
				message:    fmt.Sprintf("expired active claim held by %s", record.Claim.ActorID),
				suggestion: fmt.Sprintf("inspect %s", filepath.Join("tickets", ticketID, "claims")),
			})
		}
	}

	return findings, nil
}

func appendDerivedStateFindings(findings []doctorFinding, absRoot string, board *projectedBoard, displayRoot string) ([]doctorFinding, error) {
	suggestion := fmt.Sprintf("workboard index %s", displayRoot)

	expectedJSON := map[string]any{
		filepath.Join("indexes", "tickets_by_status.json"): buildTicketsByStatusIndex(board),
		filepath.Join("indexes", "open_claims.json"):       buildOpenClaimsIndex(board),
		filepath.Join("indexes", "agent_picklist.json"):    buildAgentPicklistIndex(board),
	}
	for relPath, expected := range expectedJSON {
		finding, err := compareDerivedJSONFile(absRoot, relPath, expected, suggestion)
		if err != nil {
			return nil, err
		}
		if finding != nil {
			findings = append(findings, *finding)
		}
	}

	queues := buildQueueContents(board)
	expectedText := map[string][]byte{
		filepath.Join("queues", "ready.txt"):       queues.ready,
		filepath.Join("queues", "blocked.txt"):     queues.blocked,
		filepath.Join("queues", "in_progress.txt"): queues.inProgress,
	}
	for relPath, expected := range expectedText {
		finding, err := compareDerivedTextFile(absRoot, relPath, expected, suggestion)
		if err != nil {
			return nil, err
		}
		if finding != nil {
			findings = append(findings, *finding)
		}
	}

	return findings, nil
}

func compareDerivedJSONFile(absRoot string, relPath string, expected any, suggestion string) (*doctorFinding, error) {
	actualData, err := os.ReadFile(filepath.Join(absRoot, relPath))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &doctorFinding{
				severity:   "warning",
				scope:      relPath,
				message:    "derived file is missing",
				suggestion: suggestion,
			}, nil
		}
		return nil, fmt.Errorf("read %s: %w", relPath, err)
	}

	actualValue := make(map[string]any)
	if err := json.Unmarshal(actualData, &actualValue); err != nil {
		return &doctorFinding{
			severity:   "warning",
			scope:      relPath,
			message:    "derived file is stale or invalid",
			suggestion: suggestion,
		}, nil
	}

	expectedData, err := marshalDerivedJSON(expected, relPath)
	if err != nil {
		return nil, err
	}
	expectedValue := make(map[string]any)
	if err := json.Unmarshal(expectedData, &expectedValue); err != nil {
		return nil, fmt.Errorf("parse expected %s: %w", relPath, err)
	}

	delete(actualValue, "generated_at")
	delete(expectedValue, "generated_at")
	if reflect.DeepEqual(actualValue, expectedValue) {
		return nil, nil
	}

	return &doctorFinding{
		severity:   "warning",
		scope:      relPath,
		message:    "derived file is stale",
		suggestion: suggestion,
	}, nil
}

func compareDerivedTextFile(absRoot string, relPath string, expected []byte, suggestion string) (*doctorFinding, error) {
	actualData, err := os.ReadFile(filepath.Join(absRoot, relPath))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &doctorFinding{
				severity:   "warning",
				scope:      relPath,
				message:    "derived file is missing",
				suggestion: suggestion,
			}, nil
		}
		return nil, fmt.Errorf("read %s: %w", relPath, err)
	}

	if bytes.Equal(actualData, expected) {
		return nil, nil
	}

	return &doctorFinding{
		severity:   "warning",
		scope:      relPath,
		message:    "derived file is stale",
		suggestion: suggestion,
	}, nil
}

func sortDoctorFindings(findings []doctorFinding) {
	sort.Slice(findings, func(i, j int) bool {
		left := doctorSeverityRank(findings[i].severity)
		right := doctorSeverityRank(findings[j].severity)
		if left == right {
			if findings[i].scope == findings[j].scope {
				return findings[i].message < findings[j].message
			}
			return findings[i].scope < findings[j].scope
		}
		return left < right
	})
}

func doctorSeverityRank(severity string) int {
	switch severity {
	case "error":
		return 0
	case "warning":
		return 1
	default:
		return 2
	}
}
