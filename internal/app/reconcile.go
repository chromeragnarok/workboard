package app

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chromeragnarok/workboard/internal/fsstore"
	"github.com/chromeragnarok/workboard/internal/parser"
	"github.com/chromeragnarok/workboard/internal/validate"
)

type reconcileReport struct {
	normalizedClaims      int
	rewrittenDerivedFiles int
}

func (report reconcileReport) hasChanges() bool {
	return report.normalizedClaims > 0 || report.rewrittenDerivedFiles > 0
}

func runReconcile(root string, stdout io.Writer, stderr io.Writer) error {
	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	problems, err := validate.Root(absRoot)
	if err != nil {
		return err
	}
	if len(problems) > 0 {
		sort.Slice(problems, func(i, j int) bool {
			if problems[i].Path == problems[j].Path {
				return problems[i].Message < problems[j].Message
			}
			return problems[i].Path < problems[j].Path
		})
		for _, problem := range problems {
			fmt.Fprintf(stderr, "%s: %s\n", problem.Path, problem.Message)
		}
		return fmt.Errorf("validation failed")
	}

	now := time.Now().UTC()
	report, err := reconcileClaims(absRoot, now)
	if err != nil {
		return err
	}

	board, err := projectBoard(absRoot, now)
	if err != nil {
		return err
	}
	if report.normalizedClaims > 0 {
		report.rewrittenDerivedFiles, err = writeAllDerivedState(absRoot, board)
		if err != nil {
			return err
		}
	} else {
		report.rewrittenDerivedFiles, err = refreshDerivedStateIfStale(absRoot, board)
		if err != nil {
			return err
		}
	}

	if !report.hasChanges() {
		fmt.Fprintf(stdout, "board already reconciled at %s\n", absRoot)
		return nil
	}

	fmt.Fprintf(stdout, "reconciled board at %s\n", absRoot)
	fmt.Fprintf(stdout, "claims normalized: %d\n", report.normalizedClaims)
	fmt.Fprintf(stdout, "derived files rewritten: %d\n", report.rewrittenDerivedFiles)
	return nil
}

func reconcileClaims(root string, now time.Time) (reconcileReport, error) {
	report := reconcileReport{}

	ticketDirs, err := fsstore.ListTicketDirs(root)
	if err != nil {
		return reconcileReport{}, err
	}

	for _, ticketDir := range ticketDirs {
		ticketID := filepath.Base(ticketDir)

		records, err := fsstore.ListClaims(root, ticketID)
		if err != nil {
			return reconcileReport{}, err
		}

		winner, winnerFound, err := winningImplementationClaim(records, now)
		if err != nil {
			return reconcileReport{}, err
		}

		for _, record := range records {
			if strings.TrimSpace(record.Claim.Status) != "active" {
				continue
			}

			expiresAt, err := parser.ParseUTCTimestamp(record.Claim.ExpiresAt)
			if err != nil {
				return reconcileReport{}, fmt.Errorf("parse claim %s expires_at: %w", record.Claim.ClaimID, err)
			}

			nextStatus := ""
			if !expiresAt.After(now) {
				nextStatus = "expired"
			} else if winnerFound && hasIntent(record.Claim.Intent, "implement") && record.Claim.ClaimID != winner.ClaimID {
				nextStatus = "superseded"
			}

			if nextStatus == "" {
				continue
			}

			record.Claim.Status = nextStatus
			if err := fsstore.WriteClaimAtPath(record.Path, record.Claim); err != nil {
				return reconcileReport{}, err
			}
			report.normalizedClaims++
		}
	}

	return report, nil
}
