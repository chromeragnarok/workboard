package app

import (
	"fmt"
	"io"
	"sort"

	"github.com/chromeragnarok/workboard/internal/validate"
)

type reconcileReport struct {
	normalizedClaims     int
	rewrittenDerivedFile int
}

func (report reconcileReport) hasChanges() bool {
	return report.normalizedClaims > 0 || report.rewrittenDerivedFile > 0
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

	report := reconcileReport{}
	if !report.hasChanges() {
		fmt.Fprintf(stdout, "board already reconciled at %s\n", absRoot)
		return nil
	}

	fmt.Fprintf(stdout, "reconciled board at %s\n", absRoot)
	return nil
}
