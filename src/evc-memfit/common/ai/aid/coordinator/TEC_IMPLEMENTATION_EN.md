# TEC Implementation

English | [简体中文](TEC_IMPLEMENTATION.md)

This document describes only the TEC (Task Evidence Contract) added by EVC-MemFit. Verifiable completion is the function enabled by this contract mechanism. It does not restate the existing MemFit Coordinator documentation.

## 1. Contract structure

`TaskContract` is defined in [penteststate/types.go](../penteststate/types.go). It contains:

- `completion_role`: `intermediate` or `final_objective`; missing values on older plans are treated as `intermediate`.
- `preconditions`: EGS state expected before the task starts.
- `required_evidence`: Evidence conditions required to complete the task.
- `expected_effects`: EGS state expected after the task completes.
- `falsification_conditions`: state conditions that invalidate the current path when matched.

`EvidenceRequirement` supports:

- `id`: acceptance requirement ID;
- `proof_type`: `tool_output`, `http_exchange`, `artifact`, or `state_change`;
- `tool_names`: tools allowed to produce the Evidence;
- `source_task_ids`: earlier tasks whose Evidence may be reused explicitly;
- `content_contains`: strings that must appear in the Evidence content;
- `min_count`: minimum Evidence count. Values at or below zero are treated as 1.

State assertions support `exists`, `not_exists`, `equals`, `not_equals`, `contains`, and `not_contains`.

## 2. Plan generation and validation

[plan_schema.go](./plan_schema.go) exposes contract fields in the Planner JSON Schema so contracts are not left only in free-form task descriptions. [task_contract_requirement.go](./task_contract_requirement.go) also sends contract instructions to the Planner, including a `required_evidence` item for every leaf task, a target matcher for the final objective, and a recommendation to keep plans at 3 to 5 key leaf tasks.

[plan_wire.go](./plan_wire.go) performs these steps while parsing a plan:

1. Read and preserve `contract` from tree nodes.
2. Call `ValidateTaskContract` to validate the role, proof types, assertion operators, and required fields.
3. In enforced-contract mode, call `ValidateRequiredTaskContract` so every executable leaf has at least one `required_evidence` item.
4. Validate that dependencies form an acyclic DAG.

`validate` in [controller.go](./controller.go) additionally requires exactly one `final_objective` leaf when enforced contracts are enabled. `ValidateTaskContract` requires the final contract to contain at least one nonempty `content_contains`, so a model summary or state description cannot replace terminal target evidence.

`content_contains` matching is case-insensitive. For example, `flag{` also matches `FLAG{`.

## 3. Contract version and digest

Each `Task` stores `ContractVersion` and `ContractDigest`. The digest is the SHA-256 hash of the JSON-serialized contract, produced by `TaskContractDigest` in [penteststate/verify.go](../penteststate/verify.go).

When a plan is parsed against a previous version:

- an unchanged contract keeps the same version and digest;
- a changed contract gets a new digest and an incremented version;
- a contract seen for the first time starts at version 1.

`Controller.startLocked` copies the Task into an Attempt as a frozen brief. When the plan is edited during execution, [execution_edit.go](./execution_edit.go) finds affected tasks, stops their Workers, archives the old attempts, and resets the new definitions to `Pending`. At completion, `attemptContractDigestMatches` recomputes the Attempt contract digest. If the Attempt contract body no longer matches the digest saved at dispatch, verification rejects it with `contract_modified`.

## 4. Dispatch

`refreshDispatchLocked` in [contract_dispatch.go](./contract_dispatch.go) controls admission in two stages:

1. Every `depends_on` task must be `Accepted`; otherwise the task remains in `waiting_dependency`. DAG dependencies are always hard constraints.
2. Once dependencies pass, the Coordinator reads the same session's EGS Snapshot and checks `preconditions`.

`YAK_EGHTP_STRICT_PRECONDITIONS` controls precondition severity:

- `1`: unmet preconditions produce `blocked_by_contract` and the Worker is not started.
- `0`: unmet preconditions remain `DispatchWarnings`; the task may run and TEC checks Evidence and terminal conditions at completion.

When dispatch is blocked, the Coordinator emits a structured `contract_precondition_blocked` message containing the task, Attempt, missing conditions, reason, and contract digest. If the Planner receives the feedback but the condition remains unresolved, the no-progress count advances. Reaching the budget marks the branch as `dead_end`.

## 5. Execution

[session.go](./session.go) gives each Worker its current `task_id` and `attempt_id`. The frozen brief contains the goal, contract, and accepted predecessor results, but a Worker cannot mark its own task accepted.

[action_submit_task_result.go](./action_submit_task_result.go) accepts only:

- `summary`;
- `artifacts`;
- `evidence_ids`.

The action description explicitly states that submission does not mean acceptance. Evidence content must already have been saved through `save_evidence`; `submit_task_result` only references Evidence IDs.

## 6. Completion verification

Accepting a task sends `Controller.applyReview` into `verifyTaskContractResultLocked` in [task_contract_verify.go](./task_contract_verify.go):

```text
accept review
  -> verify the Attempt contract digest
  -> ensure the contract exists and is valid
  -> read submitted Evidence IDs from Session Evidence
  -> obtain Evidence sources from EGS and revalidate the real tool results
  -> call VerifyTaskContractWithPolicy
  -> Accepted or Rejected
```

`submittedEvidenceRecordsLocked` deduplicates submitted Evidence IDs. If any ID is missing from the current Session Evidence Store, verification fails.

Tool provenance does not rely only on the model-provided tool name. The Coordinator uses the stored `ToolResultID` to find the Worker's actual tool result and rechecks its name and `ToolCallID`. If no matching result exists, `ToolVerified` is reset to `false`.

### Hard failures

With enforced contracts enabled, a submission is rejected when:

- the contract digest changed, producing `contract_modified`;
- a required contract is missing or malformed;
- a submitted Evidence ID does not exist;
- no Evidence satisfies the required `proof_type`;
- tool-backed Evidence has not been verified against a real tool result;
- Evidence belongs to another task or an older Attempt of the same task;
- `source_task_ids` is present and the Evidence does not come from one of those tasks;
- the `final_objective` Evidence does not match the frozen `content_contains` target;
- a `falsification_condition` matches the state Snapshot.

An explicit `source_task_ids` list is the only supported cross-task Evidence reuse path. The referenced Evidence may come from a listed predecessor task, but it must still pass proof-type and tool-provenance checks.

### Soft warnings

To avoid repeated retries over formatting-only mismatches, `VerifyTaskContractWithPolicy` keeps some sufficiency checks as `ContractWarning` values:

- an intermediate task does not match `tool_names`;
- an intermediate task does not match `content_contains`;
- the Evidence count is below `min_count`;
- `expected_effects` is not satisfied;
- a precondition is unsatisfied when `strict=0`.

`final_objective` is the exception: a terminal `content_contains` miss becomes a hard failure. Ordinary tasks can continue with warnings, but terminal evidence must contain the declared target.

## 7. Audit and dependency release

Every verification produces a `ContractAudit`. It records the task ID, Attempt ID, contract version, contract digest, pass or reject status, matched Evidence, missing Evidence, failure kind, completion role, warnings, no-progress count, and check time.

On acceptance, the Attempt becomes `accepted` and stores the audit. On rejection, it remains `rejected`; dependent tasks only recognize `accepted`, so they are not released. The audit is also emitted through the `task_contract_verified` structured event.

`Accepted` means the current leaf satisfied its frozen contract. It does not by itself prove that the overall penetration objective succeeded. The objective still depends on the unique `final_objective` leaf passing its target Evidence condition.

## 8. No-progress handling and `objective_unmet`

When completion verification fails, the Coordinator fingerprints consecutive rejections using the task, contract digest, completion role, failure kind, reason, Evidence IDs, missing requirements, warnings, and EGS update time.

- A changed fingerprint means new Evidence or state exists, so the no-progress count resets to 1.
- An unchanged fingerprint increments the count.
- At `YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS`, the branch is marked `dead_end`.

If the stopped branch reaches the unique `final_objective`, the Coordinator sets `ObjectiveUnmet` and emits `objective_unmet`. Independent branches may continue. Transient model or network errors do not enter this no-progress path.

## 9. Configuration

```bash
# Require an evidence contract for every executable leaf
export YAK_EGHTP_REQUIRE_TASK_CONTRACTS=1

# 0: convert unmet preconditions to warnings; 1: block dispatch
export YAK_EGHTP_STRICT_PRECONDITIONS=0

# Consecutive no-progress budget; default is 3
export YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS=3
```

When `YAK_EGHTP_REQUIRE_TASK_CONTRACTS` is disabled, the legacy path without required contracts remains available. Full Evidence provenance, terminal target matching, and no-progress termination are primarily intended for enforced-contract mode.

## 10. Code and tests

Main implementation:

- [plan_schema.go](./plan_schema.go): Planner contract schema;
- [task_contract_requirement.go](./task_contract_requirement.go): configuration, prompt requirements, and plan contract summary;
- [plan_wire.go](./plan_wire.go): contract propagation, version, and digest;
- [controller.go](./controller.go): DAG validation, unique terminal task, and Attempt freezing;
- [contract_dispatch.go](./contract_dispatch.go): dispatch checks and blocking feedback;
- [task_contract_verify.go](./task_contract_verify.go): Evidence loading, provenance revalidation, and audit;
- [scheduler.go](./scheduler.go): acceptance, rejection, no-progress handling, and dependency release;
- [penteststate/verify.go](../penteststate/verify.go): contract checks and hard-versus-soft policy.

Relevant tests:

- [task_contract_plan_test.go](./task_contract_plan_test.go): contract propagation, required contracts, and plan summaries;
- [plan_contract_test.go](./plan_contract_test.go): plan and contract serialization boundaries;
- [contract_version_test.go](./contract_version_test.go): versions, digests, and `contract_modified`;
- [contract_v5_test.go](./contract_v5_test.go): preconditions, unique terminal task, provenance, and no-progress budgets;
- [penteststate/verify_test.go](../penteststate/verify_test.go): proof types, provenance, terminal targets, and soft warnings.
