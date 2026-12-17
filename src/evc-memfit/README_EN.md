# EVC-MemFit: EGS and TEC Implementation

English | [简体中文](README_ZH.md)

**Evidence-Grounded and Verifiable Contract-Driven MemFit** (`EVC-MemFit = MemFit + EGS + TEC`)

This document records only the implementation changes in EVC-MemFit. EGS means **Evidence-Grounded Structured Penetration State**. TEC means **Task Evidence Contract**; verifiable completion is the function enabled by the contract mechanism.

## Problem

MemFit stores interaction Evidence and execution history, but facts discovered by earlier tasks can remain buried in long context, while a Coordinator task can be accepted from a model summary without sufficient traceable proof. These are related but separate problems:

- EGS addresses the lack of a queryable, session-scoped representation of hosts, services, vulnerabilities, credentials, access, and artifacts with traceable origins.
- TEC addresses unsupported task acceptance, contract drift, and release of dependent tasks after an invalid result.

## Modified Code

### EGS code

| File | Change |
| --- | --- |
| `common/ai/aid/penteststate/types.go` | Adds the state graph, provenance, proof types, snapshots, and task-contract data structures. |
| `common/ai/aid/penteststate/store.go` | Implements atomic state validation, merge, invalidation, aliases, and snapshots. |
| `common/ai/aid/penteststate/registry.go` | Isolates state by persistent session. |
| `common/ai/aid/penteststate/render.go` | Produces deterministic bounded state summaries. |
| `common/ai/aid/penteststate/verify.go` | Evaluates proof types, state assertions, contract validation, digests, and completion results. |
| `common/ai/aid/aireact/reactloops/action_save_evidence.go` | Extends `save_evidence` with provenance resolution, state updates, and summary publication. |

### TEC code

| File | Change |
| --- | --- |
| `common/ai/aid/coordinator/plan_schema.go` | Exposes contract fields in the Planner JSON Schema. |
| `common/ai/aid/coordinator/task_contract_requirement.go` | Supplies contract requirements, mode checks, and terminal-task policy inputs to planning. |
| `common/ai/aid/coordinator/plan_wire.go` | Carries contracts through plan parsing and assigns contract versions and digests. |
| `common/ai/aid/coordinator/controller.go` | Validates the task DAG, unique final-objective leaf, and per-attempt freeze. |
| `common/ai/aid/coordinator/contract_dispatch.go` | Checks accepted dependencies and EGS preconditions before dispatch. |
| `common/ai/aid/coordinator/task_contract_verify.go` | Loads submitted Evidence, revalidates tool provenance, and verifies the frozen contract. |
| `common/ai/aid/coordinator/scheduler.go` | Applies acceptance/rejection results, audits, no-progress handling, and dependency release. |
| `common/ai/aid/coordinator/execution_edit.go` | Invalidates active attempts when their task contract changes. |

## EGS Implementation

### Evidence-grounded state

`Observation` binds an Evidence ID to a `StateDelta`. Nodes represent `host`, `service`, `vulnerability`, `credential`, `access`, and `artifact`; typed edges represent facts such as port/service membership, exploitability, authentication, access, and derivation. Every node and edge carries `EvidenceIDs`, and every object is either `active` or `invalidated`.

`EvidenceSource` records session, runtime, task, attempt, tool call, tool result, artifact, command, and proof types. `ToolVerified` is set only when the declared source matches a real result from the current task.

### Write path and state integrity

`action_save_evidence.go` keeps the existing `save_evidence` action as the single write path:

1. `resolveEvidenceToolProvenance` matches `tool_call_id` or `tool_name` against real current-task tool results. If no identifier is supplied, it uses the most recent available result. A model-authored source that cannot be matched remains unverified.
2. `InferProofTypes` derives `tool_output`, `http_exchange`, `artifact`, and `state_change` from immutable tool/content metadata.
3. `BroadcastEvidence` writes the raw Session Evidence before `Registry.Apply` attempts the optional graph update. A graph failure leaves raw Evidence intact and returns an action error.
4. After a graph change, a bounded state summary is saved under `eghtp.pentest-state` through the existing Session Evidence channel.

`Store.Apply` uses a lock-protected clone-validate-merge-commit sequence. It rejects empty provenance, normalizes aliases, requires valid edges, and commits all changes only after the whole delta passes. Stable IDs merge attributes and Evidence IDs without duplication. Invalidated objects remain in the snapshot and can be reactivated by later positive Evidence.

`Registry` uses persistent session ID, then runtime ID, then `default`. `RenderPrompt` emits only active objects, sorted deterministically, keeps Evidence IDs, and defaults to 40 combined node/edge entries. TEC reads the full snapshot when performing completion checks.

## TEC Implementation

### 1. Structured task contract

`TaskContract` contains `completion_role`, `preconditions`, `required_evidence`, `expected_effects`, and `falsification_conditions`. `completion_role` is either `intermediate` or `final_objective`; older contracts default to intermediate.

Each `EvidenceRequirement` can declare a requirement ID, proof type, allowed tool names, source task IDs, `content_contains`, and `min_count`. Explicit `source_task_ids` is the supported cross-task reuse path: reused Evidence must still belong to a listed predecessor and pass proof-type and provenance checks.

### 2. Plan generation and validation

`plan_schema.go` exposes the contract structure directly to the Planner. `task_contract_requirement.go` adds the machine-readable planning requirements, including Evidence requirements for every executable leaf, a target matcher for the final objective, and a compact leaf-task recommendation.

`plan_wire.go` reads contracts from plan nodes, calls `ValidateTaskContract`, enforces required Evidence in contract mode, and validates that dependencies remain an acyclic graph. `controller.go` additionally requires exactly one `final_objective` leaf in contract mode.

The terminal contract must contain a nonempty `content_contains` target, and target matching is case-insensitive. This prevents a summary or intermediate observation from being substituted for the final objective evidence.

### 3. Contract versioning and dispatch-time freeze

Each task stores `ContractVersion` and `ContractDigest`. The digest is the SHA-256 value of the JSON-serialized contract produced by `TaskContractDigest`. An unchanged contract keeps its version and digest; a changed contract receives a new digest and an incremented version.

`Controller.startLocked` copies the task, including its contract, into the Attempt. This is the dispatch-time freeze. If the plan is edited, `execution_edit.go` stops affected Workers and archives their attempts. At completion, `attemptContractDigestMatches` recomputes the digest; a stale attempt is rejected with `contract_modified` instead of being judged by newer semantics.

### 4. Dispatch checks

`contract_dispatch.go` first requires every `DependsOn` task to be `Accepted`. DAG dependencies are always hard constraints. It then reads the same session's EGS snapshot and checks `preconditions`.

Contract-precondition severity is controlled by policy. In strict mode an unmet precondition produces `blocked_by_contract` and emits structured `contract_precondition_blocked` feedback. In non-strict mode the unmet condition is retained as a dispatch warning, while completion verification still applies. Repeated unresolved blocks include the task, attempt, missing conditions, reason, and contract digest in the feedback.

### 5. Completion verification

`task_contract_verify.go` constructs Evidence records from the IDs submitted by the Worker. It does not trust model-declared provenance: it looks up the stored source and rechecks `ToolResultID`, tool name, and `ToolCallID` against the current task's real tool results.

The frozen contract is then checked in this order:

1. Verify the Attempt's contract digest.
2. Load every submitted Evidence ID from the current Session Evidence Store.
3. Check task ownership, attempt ownership, proof type, source task IDs, content matchers, and minimum counts.
4. Evaluate preconditions, expected effects, and falsification conditions against the EGS snapshot.
5. For `final_objective`, require the declared target content; a miss is a hard failure.

Missing or foreign Evidence, unverified tool provenance, target mismatch at the final objective, contract modification, and a matched falsification condition reject the submission. Formatting and sufficiency deviations on ordinary intermediate tasks can remain warnings so they do not become hard completion evidence.

### 6. Audit and dependency release

Every verification creates a `ContractAudit` containing the task ID, attempt ID, contract version and digest, completion role, result, matched and missing Evidence, failure kind, warnings, no-progress count, and check time. Acceptance stores the audit and emits `task_contract_verified`; rejection keeps the attempt rejected.

Only an `Accepted` predecessor releases a dependent task. A rejected attempt therefore cannot propagate an unsupported result through the DAG. Intermediate acceptance still does not imply global success: the unique `final_objective` must pass its own target Evidence condition.

### 7. No-progress termination

Consecutive completion rejections are fingerprinted with the task, contract digest, completion role, failure kind, reason, Evidence IDs, missing requirements, warnings, and EGS update time. New Evidence or state changes the fingerprint and resets the count; an unchanged fingerprint increments it.

At `YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS`, the affected branch becomes `dead_end`. If that branch is required by the unique final objective, the Coordinator sets `ObjectiveUnmet` and emits `objective_unmet`; independent branches can continue. Transient model or network failures do not enter this counter.

## Boundaries

- EGS entities are created only from an explicit `state_delta`; they are not inferred automatically from every tool output.
- Evidence provenance and deterministic contract checks establish admissibility against the stored data. They do not guarantee that a Planner expressed the user's full semantic intent in the contract.
- The bounded state summary affects the model-visible projection only; contract verification uses the full snapshot.
- The current state registry is in memory. Snapshot serialization exists, but automatic restart recovery is not implemented.
