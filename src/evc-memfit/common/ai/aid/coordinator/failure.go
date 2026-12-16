package coordinator

import (
	"fmt"
	"strings"
	"time"

	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
)

func newFailureRecord(a Attempt, kind, reason string, recoverable bool) *penteststate.FailureRecord {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "unspecified failure"
	}
	return &penteststate.FailureRecord{
		Kind:        kind,
		Reason:      reason,
		TaskID:      a.Task.ID,
		AttemptID:   a.ID,
		DeadEnd:     kind == penteststate.FailureFalsified,
		Recoverable: recoverable,
		At:          time.Now().UTC(),
	}
}

func classifyWorkerOutcome(a Attempt, result Result, err error, cancelled bool) *penteststate.FailureRecord {
	if cancelled {
		return newFailureRecord(a, penteststate.FailureCancelled, "task cancelled", true)
	}
	if err != nil {
		kind := penteststate.FailureWorkerError
		if strings.Contains(strings.ToLower(err.Error()), "panic") {
			kind = penteststate.FailureWorkerError
		}
		return newFailureRecord(a, kind, err.Error(), true)
	}
	if strings.TrimSpace(result.Error) != "" {
		return newFailureRecord(a, penteststate.FailureToolError, result.Error, true)
	}
	if strings.TrimSpace(result.Summary) == "" {
		return newFailureRecord(a, penteststate.FailureNoResult, "worker returned no result summary", true)
	}
	return nil
}

func contractFailureRecord(a Attempt, result penteststate.ContractResult) *penteststate.FailureRecord {
	kind := result.Failure
	if kind == "" {
		kind = penteststate.FailureEvidenceMissing
	}
	reason := result.Reason
	if reason == "" {
		reason = fmt.Sprintf("task contract rejected: %s", kind)
	}
	record := newFailureRecord(a, kind, reason, kind != penteststate.FailureFalsified)
	record.MissingEvidence = append([]string(nil), result.Missing...)
	return record
}

func shrinkFailureReason(value string, max int) string {
	value = strings.TrimSpace(value)
	if max <= 0 || len(value) <= max {
		return value
	}
	return value[:max] + "..."
}
