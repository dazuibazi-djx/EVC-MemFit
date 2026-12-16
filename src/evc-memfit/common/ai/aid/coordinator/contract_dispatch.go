package coordinator

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
)

// refreshDispatchLocked computes and persists the scheduler's real admission
// decision. Dependencies remain a hard DAG constraint; only CHECKMATE-style
// contract preconditions are governed by YAK_EGHTP_STRICT_PRECONDITIONS.
func (c *Controller) refreshDispatchLocked(id string) Attempt {
	a := c.state.Attempts[id]
	if a.State != Pending {
		return a
	}
	var waiting []string
	for _, dep := range a.Task.DependsOn {
		if c.state.Attempts[dep].State != Accepted {
			waiting = append(waiting, dep)
		}
	}
	if len(waiting) > 0 {
		a.DispatchStatus = DispatchWaitingDependency
		a.DispatchReason = "等待依赖任务验收"
		a.DispatchMissing = waiting
		a.DispatchWarnings = nil
		a.ContractBlockKey = ""
		a.ContractBlockMessageSequence = 0
		c.state.Attempts[id] = a
		return a
	}

	decision := c.contractDispatchDecisionLocked(a)
	if decision.Allowed {
		a.DispatchStatus = DispatchReady
		a.DispatchReason = ""
		a.DispatchMissing = nil
		a.DispatchWarnings = append([]string(nil), decision.Warnings...)
		if a.ContractBlockKey != "" {
			// A genuine state/contract transition unblocked this task.
			a.ContractBlockKey = ""
			a.ContractBlockMessageSequence = 0
			a.NoProgressMarker = ""
			a.NoProgressCount = 0
		}
		c.state.Attempts[id] = a
		return a
	}

	a.DispatchStatus = DispatchBlockedByContract
	a.DispatchReason = decision.Result.Reason
	a.DispatchMissing = append([]string(nil), decision.Missing...)
	a.DispatchWarnings = append([]string(nil), decision.Warnings...)
	c.advanceContractBlockLocked(&a, decision)
	if current := c.state.Attempts[id]; current.State != Pending {
		return current
	}
	c.state.Attempts[id] = a
	return a
}

func (c *Controller) advanceContractBlockLocked(a *Attempt, decision contractDispatchDecision) {
	if a.ContractBlockKey != decision.Key {
		a.ContractBlockKey = decision.Key
		a.ContractBlockMessageSequence = 0
		a.NoProgressCount = 1
	} else if a.ContractBlockMessageSequence > 0 && c.state.CheckedThrough >= a.ContractBlockMessageSequence {
		// The Planner consumed the previous blocker without unblocking it. Count
		// that decision boundary, not every unrelated scheduler tick as a round.
		a.NoProgressCount++
		a.ContractBlockMessageSequence = 0
	}
	if a.NoProgressCount >= maxConsecutiveNoProgress() {
		reason := fmt.Sprintf("契约前置连续阻塞达到预算 %d；branch=dead_end；缺失=%s", a.NoProgressCount, strings.Join(a.DispatchMissing, ", "))
		c.markObjectiveUnmetLocked(a.Task.ID, reason)
		return
	}
	if a.ContractBlockMessageSequence != 0 {
		return
	}
	refs := append([]string(nil), a.DispatchMissing...)
	if a.Task.ContractDigest != "" {
		refs = append(refs, "contract:"+a.Task.ContractDigest)
	}
	c.enqueueLocked(
		"contract_precondition_blocked",
		a.Task.ID,
		a.ID,
		"contract_precondition_blocked；缺失="+strings.Join(a.DispatchMissing, ", ")+"；原因="+a.DispatchReason+"；修复 contract.preconditions 或结构状态后重新提交计划。",
		refs,
		true,
	)
	a.ContractBlockMessageSequence = c.state.NextMessage
}

// recordContractNoProgressLocked compares the durable evidence/contract/state
// fingerprint of consecutive rejections. New evidence or new state counts as
// progress and resets the budget; transient model/API/network failures never
// enter this path.
func (c *Controller) recordContractNoProgressLocked(a *Attempt, result penteststate.ContractResult) bool {
	evidences := append([]string(nil), result.Evidence...)
	missing := append([]string(nil), result.Missing...)
	warnings := make([]string, 0, len(result.Warnings))
	for _, warning := range result.Warnings {
		warnings = append(warnings, warning.Code+":"+warning.RequirementID+":"+warning.Message)
	}
	sort.Strings(evidences)
	sort.Strings(missing)
	sort.Strings(warnings)
	material := strings.Join([]string{
		a.Task.ID,
		a.Task.ContractDigest,
		string(penteststate.CompletionRoleOf(a.Task.Contract)),
		result.Failure,
		result.Reason,
		strings.Join(evidences, "\x1f"),
		strings.Join(missing, "\x1f"),
		strings.Join(warnings, "\x1f"),
		c.contractStateSnapshotLocked().UpdatedAt.UTC().String(),
	}, "\x1e")
	sum := sha256.Sum256([]byte(material))
	marker := fmt.Sprintf("%x", sum[:16])
	if marker == a.NoProgressMarker {
		a.NoProgressCount++
	} else {
		a.NoProgressMarker = marker
		a.NoProgressCount = 1
	}
	return a.NoProgressCount >= maxConsecutiveNoProgress()
}

// markObjectiveUnmetLocked resolves the affected downstream branch as an
// explicit dead end. Cancelled-with-reason is intentionally used so the normal
// report path can publish a partial result instead of waiting for an
// unreachable acceptance forever.
func (c *Controller) markObjectiveUnmetLocked(startID string, reason string) {
	affected := map[string]bool{startID: true}
	for changed := true; changed; {
		changed = false
		for id, a := range c.state.Attempts {
			for _, dep := range a.Task.DependsOn {
				if affected[dep] && !affected[id] {
					affected[id] = true
					changed = true
				}
			}
		}
	}
	// A dead-end is only a global objective failure when it cuts off the one
	// final_objective leaf. Independent branches may still produce the final
	// target evidence, so they must remain schedulable.
	terminalAffected := false
	for id := range affected {
		if penteststate.CompletionRoleOf(c.state.Attempts[id].Task.Contract) == penteststate.CompletionRoleFinalObjective {
			terminalAffected = true
			break
		}
	}
	for id := range affected {
		a := c.state.Attempts[id]
		if a.State == Accepted || a.State == Running || a.State == Cancelling {
			continue
		}
		a.State = Cancelled
		a.ReviewReason = reason
		a.Failure = newFailureRecord(a, penteststate.FailureObjectiveUnmet, reason, false)
		a.Failure.DeadEnd = true
		a.DispatchStatus = DispatchBlockedByContract
		a.DispatchReason = reason
		c.archiveLocked(a)
		c.queueResultLocked(a)
		c.state.Attempts[id] = a
	}
	c.state.Report.Submitted = false
	if !terminalAffected {
		c.enqueueLocked("task_settled", startID, c.state.Attempts[startID].ID,
			reason+"；branch=dead_end；其他独立分支仍可继续执行。", []string{startID}, false)
		return
	}
	transitioned := !c.state.ObjectiveUnmet
	c.state.ObjectiveUnmet = true
	c.state.ObjectiveUnmetReason = reason
	c.state.Finished = false
	c.state.Report.Submitted = false
	if transitioned {
		c.enqueueLocked("objective_unmet", startID, c.state.Attempts[startID].ID, reason+"；停止无进展重试，汇总已验证事实并生成部分失败报告。", nil, false)
	}
}

func (c *Controller) clearObjectiveUnmetLocked() {
	c.state.ObjectiveUnmet = false
	c.state.ObjectiveUnmetReason = ""
}
