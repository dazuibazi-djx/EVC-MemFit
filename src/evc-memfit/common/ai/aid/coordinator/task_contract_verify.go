package coordinator

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/yaklang/yaklang/common/ai/aid/aicommon"
	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
)

func buildContractAudit(a Attempt, result penteststate.ContractResult) *penteststate.ContractAudit {
	status := penteststate.ContractAuditRejected
	if result.Passed {
		status = penteststate.ContractAuditPassed
	}
	return &penteststate.ContractAudit{
		TaskID:           a.Task.ID,
		AttemptID:        a.ID,
		ContractVersion:  a.Task.ContractVersion,
		ContractDigest:   a.Task.ContractDigest,
		Status:           status,
		ContractRequired: taskContractsRequired(),
		MatchedEvidence:  append([]string(nil), result.Evidence...),
		MissingEvidence:  append([]string(nil), result.Missing...),
		FailureKind:      result.Failure,
		Reason:           result.Reason,
		CompletionRole:   string(penteststate.CompletionRoleOf(a.Task.Contract)),
		Warnings:         append([]penteststate.ContractWarning(nil), result.Warnings...),
		NoProgressCount:  a.NoProgressCount,
		CheckedAt:        time.Now().UTC(),
	}
}

type contractEvidenceProvider interface {
	GetPersistentSessionID() string
	GetSessionPromptState() *aicommon.SessionPromptState
}

type contractToolProvenanceProvider interface {
	coordinatorToolResult(taskID string, resultID int64) (toolName, toolCallID string, ok bool)
}

func contractSessionID(cfg aicommon.AICallerConfigIf) string {
	if cfg == nil {
		return "default"
	}
	if provider, ok := cfg.(contractEvidenceProvider); ok {
		if id := strings.TrimSpace(provider.GetPersistentSessionID()); id != "" {
			return id
		}
	}
	if id := strings.TrimSpace(cfg.GetRuntimeId()); id != "" {
		return id
	}
	return "default"
}

func (c *Controller) contractStateSnapshotLocked() penteststate.Snapshot {
	return penteststate.DefaultRegistry().Store(contractSessionID(c.resultConfig)).Snapshot()
}

type contractDispatchDecision struct {
	Allowed  bool
	Strict   bool
	Key      string
	Missing  []string
	Warnings []string
	Result   penteststate.ContractResult
}

// contractDispatchDecisionLocked checks CHECKMATE-style preconditions. In v5,
// strict=0 records a visible warning and allows dispatch; strict=1 prevents
// dispatch and exposes the same structured reason immediately to the Planner.
// Evidence and expected effects are still checked after execution.
func (c *Controller) contractDispatchDecisionLocked(a Attempt) contractDispatchDecision {
	decision := contractDispatchDecision{Strict: strictContractPreconditions(), Allowed: true}
	if a.Task.Contract == nil {
		if taskContractsRequired() {
			decision.Allowed = false
			decision.Result = penteststate.ContractResult{
				Passed: false, Failure: penteststate.FailureContractMissing,
				Reason: "task contract is required",
			}
			decision.Key = c.contractBlockKeyLocked(a, decision.Result)
			return decision
		}
		return decision
	}
	if len(a.Task.Contract.Preconditions) == 0 {
		return decision
	}
	decision.Result = penteststate.CheckPreconditions(a.Task.Contract, c.contractStateSnapshotLocked())
	if decision.Result.Passed {
		return decision
	}
	decision.Missing = append([]string(nil), decision.Result.Missing...)
	if decision.Missing == nil {
		decision.Missing = []string{decision.Result.Reason}
	}
	if decision.Strict {
		decision.Allowed = false
		decision.Key = c.contractBlockKeyLocked(a, decision.Result)
		return decision
	}
	for _, warning := range decision.Result.Warnings {
		decision.Warnings = append(decision.Warnings, warning.Message)
	}
	if len(decision.Warnings) == 0 {
		decision.Warnings = append(decision.Warnings, decision.Result.Reason)
	}
	return decision
}

func (c *Controller) contractBlockKeyLocked(a Attempt, result penteststate.ContractResult) string {
	state := c.contractStateSnapshotLocked()
	material := strings.Join([]string{
		a.Task.ID,
		a.Task.ContractDigest,
		strings.Join(result.Missing, "\x1f"),
		result.Reason,
		state.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}, "\x1e")
	sum := sha256.Sum256([]byte(material))
	return fmt.Sprintf("%x", sum[:16])
}

func (c *Controller) contractAllowsDispatchLocked(a Attempt) bool {
	return c.contractDispatchDecisionLocked(a).Allowed
}

func (c *Controller) verifyTaskContractResultLocked(a Attempt) (penteststate.ContractResult, error) {
	if !attemptContractDigestMatches(a) {
		return penteststate.ContractResult{
			Passed:  false,
			Failure: penteststate.FailureContractModified,
			Reason:  "task contract changed after the execution attempt was frozen",
		}, nil
	}
	if a.Task.Contract == nil {
		if taskContractsRequired() {
			return penteststate.ContractResult{
				Passed:  false,
				Failure: penteststate.FailureContractMissing,
				Reason:  "task contract is required",
			}, nil
		}
		return penteststate.ContractResult{Passed: true, Reason: "task has no contract"}, nil
	}
	if c.resultConfig == nil {
		return penteststate.ContractResult{
			Passed:  false,
			Failure: penteststate.FailureEvidenceMissing,
			Reason:  "task contract verification requires an attached runtime config",
		}, nil
	}
	records, err := c.submittedEvidenceRecordsLocked(a)
	if err != nil {
		return penteststate.ContractResult{
			Passed:  false,
			Failure: penteststate.FailureEvidenceMissing,
			Reason:  err.Error(),
		}, nil
	}
	if taskContractsRequired() {
		if err := penteststate.ValidateRequiredTaskContract(a.Task.Contract); err != nil {
			return penteststate.ContractResult{
				Passed:  false,
				Failure: penteststate.FailureContractMissing,
				Reason:  err.Error(),
			}, nil
		}
	}
	result := penteststate.VerifyTaskContract(a.Task.Contract, c.contractStateSnapshotLocked(), records)
	if taskContractsRequired() {
		result = penteststate.VerifyTaskContractWithPolicy(
			a.Task.Contract,
			c.contractStateSnapshotLocked(),
			records,
			penteststate.ContractVerification{
				OwnerTaskID:               a.Task.ID,
				AttemptID:                 a.ID,
				StrictPreconditions:       strictContractPreconditions(),
				RequireEvidenceProvenance: true,
			},
		)
	}
	return result, nil
}

func attemptContractDigestMatches(a Attempt) bool {
	if a.Task.ContractDigest == "" {
		return true // legacy snapshots predate contract identity metadata
	}
	return penteststate.TaskContractDigest(a.Task.Contract) == a.Task.ContractDigest
}

func (c *Controller) submittedEvidenceRecordsLocked(a Attempt) ([]penteststate.EvidenceRecord, error) {
	provider, ok := c.resultConfig.(contractEvidenceProvider)
	if !ok || provider.GetSessionPromptState() == nil {
		return nil, fmt.Errorf("runtime does not expose Session Evidence")
	}
	store := aicommon.UnmarshalEvidenceStore(provider.GetSessionPromptState().GetSessionEvidence())
	items := make(map[string]aicommon.EvidenceItem, len(store.Items))
	for _, item := range store.Items {
		items[item.ID] = item
	}
	state := c.contractStateSnapshotLocked()
	records := make([]penteststate.EvidenceRecord, 0, len(a.Result.EvidenceIDs))
	seen := make(map[string]bool)
	for _, id := range a.Result.EvidenceIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		item, exists := items[id]
		if !exists {
			return nil, fmt.Errorf("submitted Evidence ID %q does not exist", id)
		}
		source := state.Evidence[id]
		source = c.revalidateToolProvenanceLocked(source)
		records = append(records, penteststate.EvidenceRecord{
			ID:         id,
			Content:    item.Content,
			Source:     source,
			ProofTypes: append([]string(nil), source.ProofTypes...),
		})
	}
	return records, nil
}

func (c *Controller) revalidateToolProvenanceLocked(source penteststate.EvidenceSource) penteststate.EvidenceSource {
	if !source.ToolVerified || source.ToolResultID <= 0 {
		source.ToolVerified = false
		return source
	}
	provider, ok := c.host.(contractToolProvenanceProvider)
	if !ok {
		source.ToolVerified = false
		return source
	}
	toolName, toolCallID, found := provider.coordinatorToolResult(source.TaskID, source.ToolResultID)
	if !found {
		source.ToolVerified = false
		return source
	}
	if source.ToolName != "" && !strings.EqualFold(strings.TrimSpace(source.ToolName), strings.TrimSpace(toolName)) {
		source.ToolVerified = false
		return source
	}
	if source.ToolCallID != "" && strings.TrimSpace(source.ToolCallID) != strings.TrimSpace(toolCallID) {
		source.ToolVerified = false
		return source
	}
	source.ToolName, source.ToolCallID = toolName, toolCallID
	return source
}
