package coordinator

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
)

func contractVersionPlan(evidence string) string {
	return `{"main_task":"root","main_task_goal":"verify contract","tasks":[{"subtask_name":"verify","subtask_goal":"collect proof","subtask_identifier":"verify","contract":{"required_evidence":[{"id":"` + evidence + `","proof_type":"http_exchange"}]}}]}`
}

func TestTaskContractVersionIsStableAndAdvancesOnChange(t *testing.T) {
	first, err := ParsePlan(contractVersionPlan("proof"), "plan", nil)
	require.NoError(t, err)
	require.Len(t, first.Tasks, 1)
	require.Equal(t, uint64(1), first.Tasks[0].ContractVersion)
	require.NotEmpty(t, first.Tasks[0].ContractDigest)
	firstDigest := first.Tasks[0].ContractDigest

	unchanged, err := ParsePlan(contractVersionPlan("proof"), "plan", first)
	require.NoError(t, err)
	require.Equal(t, uint64(1), unchanged.Tasks[0].ContractVersion)
	require.Equal(t, firstDigest, unchanged.Tasks[0].ContractDigest)

	changed, err := ParsePlan(contractVersionPlan("proof-v2"), "plan", first)
	require.NoError(t, err)
	require.Equal(t, uint64(2), changed.Tasks[0].ContractVersion)
	require.NotEqual(t, firstDigest, changed.Tasks[0].ContractDigest)
}

func TestFrozenAttemptRejectsContractMutation(t *testing.T) {
	contract := &penteststate.TaskContract{RequiredEvidence: []penteststate.EvidenceRequirement{{
		ID: "proof", ProofType: penteststate.ProofHTTPExchange,
	}}}
	digest := penteststate.TaskContractDigest(contract)
	a := Attempt{ID: 7, Task: Task{
		ID: "task-a", Contract: contract, ContractVersion: 1, ContractDigest: digest,
	}}
	require.True(t, attemptContractDigestMatches(a))

	contract.RequiredEvidence[0].ID = "weakened-proof"
	require.False(t, attemptContractDigestMatches(a))
	result, err := (&Controller{}).verifyTaskContractResultLocked(a)
	require.NoError(t, err)
	require.False(t, result.Passed)
	require.Equal(t, penteststate.FailureContractModified, result.Failure)
}

func TestContractAuditRecordsAttemptVersionAndDigest(t *testing.T) {
	contract := &penteststate.TaskContract{RequiredEvidence: []penteststate.EvidenceRequirement{{
		ID: "proof", ProofType: penteststate.ProofHTTPExchange,
	}}}
	a := Attempt{ID: 9, Task: Task{
		ID: "task-a", Contract: contract, ContractVersion: 3,
		ContractDigest: penteststate.TaskContractDigest(contract),
	}}
	audit := buildContractAudit(a, penteststate.ContractResult{Passed: true, Reason: "ok"})
	require.Equal(t, uint64(3), audit.ContractVersion)
	require.Equal(t, a.Task.ContractDigest, audit.ContractDigest)
}

func TestPlanPatchAdvancesContractVersionWithoutReusingOldDigest(t *testing.T) {
	raw := contractVersionPlan("proof")
	p, err := ParsePlan(raw, "plan", nil)
	require.NoError(t, err)
	c := New(context.Background(), &testHost{plan: p}, 1)
	c.patchDir = t.TempDir()
	t.Cleanup(c.Close)
	_, err = c.CreatePlan(context.Background(), raw, "plan")
	require.NoError(t, err)

	before := c.Snapshot().Plan.Tasks[0]
	require.Equal(t, uint64(1), before.ContractVersion)
	_, err = c.ModifyPlan(context.Background(), map[string]any{
		"tasks_patch": []any{taskOperation("update", before.ID, map[string]any{
			"contract": map[string]any{"required_evidence": []any{map[string]any{
				"id": "proof-v2", "proof_type": "http_exchange",
			}}},
		})},
	})
	require.NoError(t, err)
	after := c.Snapshot().Plan.Tasks[0]
	require.Equal(t, uint64(2), after.ContractVersion)
	require.NotEqual(t, before.ContractDigest, after.ContractDigest)
}
