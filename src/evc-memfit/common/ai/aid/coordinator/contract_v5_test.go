package coordinator

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
)

type contractProvenanceTestHost struct {
	Host
	taskID     string
	resultID   int64
	toolName   string
	toolCallID string
}

func (h *contractProvenanceTestHost) coordinatorToolResult(taskID string, resultID int64) (string, string, bool) {
	if taskID != h.taskID || resultID != h.resultID {
		return "", "", false
	}
	return h.toolName, h.toolCallID, true
}

func TestStrictPreconditionsAreVisibleAndDeduplicated(t *testing.T) {
	t.Setenv(requireTaskContractsEnv, "1")
	t.Setenv(strictPreconditionsEnv, "1")
	t.Setenv(maxConsecutiveNoProgressEnv, "2")
	contract := &penteststate.TaskContract{
		CompletionRole:   penteststate.CompletionRoleFinalObjective,
		Preconditions:    []penteststate.StateAssertion{{NodeID: "service:target:80", Operator: "exists"}},
		RequiredEvidence: []penteststate.EvidenceRequirement{{ID: "flag", ProofType: penteststate.ProofHTTPExchange, ContentContains: []string{"flag{"}}},
	}
	task := Task{ID: "final", Index: "1", Name: "verify target", Goal: "obtain target flag", Contract: contract, ContractDigest: penteststate.TaskContractDigest(contract)}
	p := &Plan{Tasks: []Task{task}}
	c := New(context.Background(), nil, 1)
	t.Cleanup(c.Close)
	c.mu.Lock()
	c.state = Snapshot{Schema: 2, Phase: PhaseExec, Plan: p, Attempts: map[string]Attempt{"final": {Task: task, State: Pending}}}
	a := c.refreshDispatchLocked("final")
	c.mu.Unlock()
	require.Equal(t, DispatchBlockedByContract, a.DispatchStatus)
	require.Equal(t, 1, a.NoProgressCount)
	require.Contains(t, c.PromptStatus(), "Dispatch: blocked_by_contract")
	require.Contains(t, c.PromptStatus(), "service:target:80")
	snapshot := c.Snapshot()
	require.Len(t, snapshot.Inbox, 1)
	require.Equal(t, "contract_precondition_blocked", snapshot.Inbox[0].Type)

	// Repeated scheduler observation before the Planner checks the message must
	// not create duplicate notifications or consume the no-progress budget.
	c.mu.Lock()
	a = c.refreshDispatchLocked("final")
	c.mu.Unlock()
	require.Len(t, c.Snapshot().Inbox, 1)
	require.Equal(t, 1, a.NoProgressCount)

	c.mu.Lock()
	c.state.CheckedThrough = c.state.Inbox[0].Sequence
	a = c.refreshDispatchLocked("final")
	c.mu.Unlock()
	require.Equal(t, Cancelled, a.State)
	require.True(t, c.Snapshot().ObjectiveUnmet)
	require.NotNil(t, a.Failure)
	require.Equal(t, penteststate.FailureObjectiveUnmet, a.Failure.Kind)
	require.True(t, a.Failure.DeadEnd)
}

func TestNonStrictPreconditionsWarnButAllowDispatch(t *testing.T) {
	t.Setenv(requireTaskContractsEnv, "1")
	t.Setenv(strictPreconditionsEnv, "0")
	contract := &penteststate.TaskContract{
		CompletionRole:   penteststate.CompletionRoleFinalObjective,
		Preconditions:    []penteststate.StateAssertion{{NodeID: "service:missing", Operator: "exists"}},
		RequiredEvidence: []penteststate.EvidenceRequirement{{ID: "flag", ProofType: penteststate.ProofHTTPExchange, ContentContains: []string{"flag{"}}},
	}
	task := Task{ID: "final", Index: "1", Name: "verify", Goal: "obtain flag", Contract: contract}
	c := New(context.Background(), nil, 1)
	t.Cleanup(c.Close)
	c.mu.Lock()
	c.state = Snapshot{Schema: 2, Phase: PhaseExec, Plan: &Plan{Tasks: []Task{task}}, Attempts: map[string]Attempt{"final": {Task: task, State: Pending}}}
	a := c.refreshDispatchLocked("final")
	c.mu.Unlock()
	require.Equal(t, DispatchReady, a.DispatchStatus)
	require.NotEmpty(t, a.DispatchWarnings)
	status := c.PromptStatus()
	require.Contains(t, status, "Dispatch: ready")
	require.Contains(t, status, "Contract dispatch warnings")
}

func TestIndependentBranchDeadEndKeepsGlobalObjectiveOpen(t *testing.T) {
	reconContract := &penteststate.TaskContract{CompletionRole: penteststate.CompletionRoleIntermediate}
	finalContract := &penteststate.TaskContract{CompletionRole: penteststate.CompletionRoleFinalObjective}
	recon := Task{ID: "recon", Index: "1", Name: "recon", Goal: "collect", Contract: reconContract}
	final := Task{ID: "final", Index: "2", Name: "final", Goal: "prove", Contract: finalContract}
	c := New(context.Background(), nil, 1)
	t.Cleanup(c.Close)
	c.mu.Lock()
	c.state = Snapshot{Phase: PhaseExec, Plan: &Plan{Tasks: []Task{recon, final}}, Attempts: map[string]Attempt{
		"recon": {Task: recon, ID: 11, State: Pending},
		"final": {Task: final, ID: 12, State: Pending},
	}}
	c.markObjectiveUnmetLocked("recon", "independent branch exhausted")
	c.mu.Unlock()

	snapshot := c.Snapshot()
	require.False(t, snapshot.ObjectiveUnmet, "an unrelated dead branch must not close the final objective")
	require.Equal(t, Cancelled, snapshot.Attempts["recon"].State)
	require.Equal(t, Pending, snapshot.Attempts["final"].State)
	require.Contains(t, snapshot.Inbox[0].Summary, "其他独立分支仍可继续执行")
}

func TestExplicitRetryReopensObjectiveWithoutResettingNoProgressBudget(t *testing.T) {
	contract := &penteststate.TaskContract{
		CompletionRole:   penteststate.CompletionRoleFinalObjective,
		RequiredEvidence: []penteststate.EvidenceRequirement{{ID: "flag", ProofType: penteststate.ProofHTTPExchange, ContentContains: []string{"flag{"}}},
	}
	target := Task{ID: "final", Index: "1", Name: "final", Goal: "prove", Contract: contract}
	occupied := Task{ID: "occupied", Index: "2", Name: "occupied", Goal: "hold slot"}
	c := New(context.Background(), nil, 1)
	t.Cleanup(c.Close)
	c.mu.Lock()
	c.automatic = true
	c.state = Snapshot{Phase: PhaseExec, Plan: &Plan{Tasks: []Task{target, occupied}}, Attempts: map[string]Attempt{
		"final":    {Task: target, ID: 9, State: Cancelled, ReviewReason: "exhausted", NoProgressCount: 3},
		"occupied": {Task: occupied, ID: 10, State: Running},
	}, ObjectiveUnmet: true, ObjectiveUnmetReason: "exhausted"}
	c.workers["occupied"] = func() {}
	c.mu.Unlock()
	retried, err := c.RetryTask("final", 9, "switch to a different branch")
	require.NoError(t, err)
	require.Len(t, retried, 1)

	snapshot := c.Snapshot()
	require.False(t, snapshot.ObjectiveUnmet)
	require.Equal(t, Pending, snapshot.Attempts["final"].State)
	require.Equal(t, 3, snapshot.Attempts["final"].NoProgressCount, "repeating the same failure remains bounded")
}

func TestEnforcedContractsRequireExactlyOneFinalObjective(t *testing.T) {
	t.Setenv(requireTaskContractsEnv, "1")
	valid := `{"name":"root","goal":"verify","subtasks":[{"name":"recon","goal":"collect","semantic_identifier":"recon","contract":{"completion_role":"intermediate","required_evidence":[{"id":"recon","proof_type":"http_exchange"}]}},{"name":"flag","goal":"prove target","semantic_identifier":"flag","depends_on":["recon"],"contract":{"completion_role":"final_objective","required_evidence":[{"id":"flag","proof_type":"http_exchange","content_contains":["flag{"]}]}}]}`
	plan, err := ParsePlan(valid, "document", nil)
	require.NoError(t, err)
	require.Len(t, plan.Tasks, 2)

	missingFinal := `{"name":"root","goal":"verify","subtasks":[{"name":"recon","goal":"collect","semantic_identifier":"recon","contract":{"completion_role":"intermediate","required_evidence":[{"id":"recon","proof_type":"http_exchange"}]}}]}`
	_, err = ParsePlan(missingFinal, "document", nil)
	require.ErrorContains(t, err, "exactly one final_objective")

	twoFinals := `{"name":"root","goal":"verify","subtasks":[{"name":"a","goal":"a","semantic_identifier":"a","contract":{"completion_role":"final_objective","required_evidence":[{"id":"a","proof_type":"http_exchange","content_contains":["flag{"]}]}},{"name":"b","goal":"b","semantic_identifier":"b","contract":{"completion_role":"final_objective","required_evidence":[{"id":"b","proof_type":"http_exchange","content_contains":["flag{"]}]}}]}`
	_, err = ParsePlan(twoFinals, "document", nil)
	require.ErrorContains(t, err, "exactly one final_objective")
}

func TestContractNoProgressResetsWhenEvidenceChanges(t *testing.T) {
	t.Setenv(maxConsecutiveNoProgressEnv, "2")
	contract := &penteststate.TaskContract{RequiredEvidence: []penteststate.EvidenceRequirement{{ID: "proof", ProofType: penteststate.ProofHTTPExchange}}}
	a := Attempt{Task: Task{ID: "task", Contract: contract, ContractDigest: penteststate.TaskContractDigest(contract)}}
	c := New(context.Background(), nil, 1)
	t.Cleanup(c.Close)
	first := penteststate.ContractResult{Passed: false, Failure: penteststate.FailureEvidenceMissing, Reason: "missing target", Evidence: []string{"evidence-1"}}
	require.False(t, c.recordContractNoProgressLocked(&a, first))
	require.True(t, c.recordContractNoProgressLocked(&a, first))
	require.Equal(t, 2, a.NoProgressCount)

	first.Evidence = []string{"evidence-2"}
	require.False(t, c.recordContractNoProgressLocked(&a, first))
	require.Equal(t, 1, a.NoProgressCount, "new evidence must reset the consecutive budget")
}

func TestPlanSchemaExposesCompletionRole(t *testing.T) {
	schema := planSchema("#/properties/plan/definitions/task")
	task := schema["definitions"].(map[string]any)["task"].(map[string]any)
	contract := task["properties"].(map[string]any)["contract"].(map[string]any)
	properties := contract["properties"].(map[string]any)
	require.Contains(t, properties, "completion_role")
}

func TestEvidenceProvenanceIsRevalidatedAgainstWorkerToolResults(t *testing.T) {
	c := &Controller{host: &contractProvenanceTestHost{
		taskID: "task-a", resultID: 77, toolName: "do_http_request", toolCallID: "call-77",
	}}
	valid := c.revalidateToolProvenanceLocked(penteststate.EvidenceSource{
		TaskID: "task-a", ToolResultID: 77, ToolName: "fabricated-name", ToolVerified: true,
	})
	require.False(t, valid.ToolVerified)
	valid = c.revalidateToolProvenanceLocked(penteststate.EvidenceSource{
		TaskID: "task-a", ToolResultID: 77, ToolVerified: true,
	})
	require.True(t, valid.ToolVerified)
	require.Equal(t, "do_http_request", valid.ToolName)
	require.Equal(t, "call-77", valid.ToolCallID)
}
