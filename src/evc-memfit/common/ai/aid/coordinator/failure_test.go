package coordinator

import (
	"errors"
	"strings"
	"testing"

	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
)

func TestClassifyWorkerOutcome(t *testing.T) {
	a := Attempt{Task: Task{ID: "task-a"}, ID: 7}
	tests := []struct {
		name      string
		result    Result
		err       error
		cancelled bool
		want      string
	}{
		{name: "cancel", cancelled: true, want: penteststate.FailureCancelled},
		{name: "worker error", err: errors.New("worker failed"), want: penteststate.FailureWorkerError},
		{name: "tool error", result: Result{Error: "command failed"}, want: penteststate.FailureToolError},
		{name: "no result", result: Result{}, want: penteststate.FailureNoResult},
		{name: "success", result: Result{Summary: "done"}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := classifyWorkerOutcome(a, tt.result, tt.err, tt.cancelled)
			got := ""
			if record != nil {
				got = record.Kind
			}
			if got != tt.want {
				t.Fatalf("kind=%q want=%q record=%#v", got, tt.want, record)
			}
		})
	}
}

func TestContractFailureRecordMarksFalsifiedAsDeadEnd(t *testing.T) {
	a := Attempt{Task: Task{ID: "task-a"}, ID: 7}
	record := contractFailureRecord(a, penteststate.ContractResult{
		Passed:  false,
		Failure: penteststate.FailureFalsified,
		Reason:  "hypothesis invalidated",
	})
	if !record.DeadEnd || record.Recoverable {
		t.Fatalf("falsified path must be a non-recoverable dead end: %#v", record)
	}
}

func TestPromptStatusShowsStructuredFailure(t *testing.T) {
	task := Task{ID: "task-a", Index: "1", Name: "verify"}
	snapshot := Snapshot{
		Phase: PhaseExec,
		Plan:  &Plan{Tasks: []Task{task}},
		Attempts: map[string]Attempt{
			"task-a": {
				Task: task, ID: 3, State: Rejected,
				Failure: &penteststate.FailureRecord{
					Kind: penteststate.FailureEvidenceMissing, Reason: "missing proof",
					TaskID: "task-a", AttemptID: 3, MissingEvidence: []string{"proof-1"}, Recoverable: true,
				},
			},
		},
	}
	status := snapshot.PromptStatus()
	for _, want := range []string{"Failure: kind=evidence_unsatisfied", "Missing evidence: proof-1", "recoverable=true"} {
		if !strings.Contains(status, want) {
			t.Fatalf("status missing %q:\n%s", want, status)
		}
	}
}

func TestPromptStatusShowsDeadEndHistory(t *testing.T) {
	task := Task{ID: "task-a", Index: "1", Name: "verify"}
	snapshot := Snapshot{
		Phase: PhaseExec,
		Plan:  &Plan{Tasks: []Task{task}},
		Attempts: map[string]Attempt{
			"task-a": {Task: task, ID: 2, State: Pending},
		},
		History: map[string][]Attempt{
			"task-a": {{
				Task: task, ID: 1, State: Rejected,
				Failure: &penteststate.FailureRecord{
					Kind: penteststate.FailureFalsified, Reason: "invalidated", TaskID: "task-a", AttemptID: 1, DeadEnd: true,
				},
			}},
		},
	}
	status := snapshot.PromptStatus()
	if !strings.Contains(status, "最近结构化失败历史") || !strings.Contains(status, "dead_end=true") {
		t.Fatalf("dead-end history missing:\n%s", status)
	}
}
