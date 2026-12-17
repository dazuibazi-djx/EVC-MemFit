# MemFit-EGS: EGS Implementation

English | [简体中文](README_ZH.md)

This document records only the implementation of EGS (Evidence-Grounded Structured Penetration State). `MemFit-EGS = MemFit + EGS`.

## Problem

MemFit already stores raw Evidence and execution history, but earlier observations can be scattered across long sessions. A later task therefore cannot reliably query the discovered hosts, services, vulnerabilities, credentials, access states, and artifacts as one current state, nor can it easily trace each fact back to the interaction that produced it. EGS adds a session-scoped structured state above the existing Evidence Store; raw Evidence remains authoritative.

## Modified Code

| File | Change |
| --- | --- |
| `common/ai/aid/penteststate/types.go` | Defines `Observation`, `StateDelta`, nodes, edges, statuses, `EvidenceSource`, proof types, and `Snapshot`. |
| `common/ai/aid/penteststate/store.go` | Implements atomic validation and merging, stable-ID deduplication, field normalization, invalidation, and snapshots. |
| `common/ai/aid/penteststate/registry.go` | Keeps one state store per persistent session and exposes the default registry. |
| `common/ai/aid/penteststate/render.go` | Produces a deterministic, bounded view of active state for later tasks. |
| `common/ai/aid/penteststate/verify.go` | Provides proof-type and state-assertion primitives used to evaluate evidence-backed state conditions. |
| `common/ai/aid/aireact/reactloops/action_save_evidence.go` | Extends `save_evidence` so one Evidence write can also update the structured state and publish a summary. |

## Implementation

### 1. Evidence-grounded state model

`Observation` binds an existing Evidence ID to a `StateDelta`. A delta can add or update nodes and edges, or invalidate existing IDs. The model uses six node types (`host`, `service`, `vulnerability`, `credential`, `access`, `artifact`) and relation types such as `has_port`, `runs_service`, `has_vulnerability`, `enables`, `requires`, `authenticates`, `accesses`, and `contains`.

Every node and edge has a nonempty `EvidenceIDs` provenance set. A state object is either `active` or `invalidated`. `EvidenceSource` records the session, runtime, task, attempt, tool call, tool result, artifact path, command, and proof types. `ToolVerified` is set only after the model-declared source is matched to an actual tool result.

### 2. Evidence and state write path

The implementation extends the existing `save_evidence` action instead of adding a second evidence channel.

1. The action parses optional `state_delta` JSON. An empty delta only saves Evidence; a nonempty delta must be structurally valid.
2. `resolveEvidenceToolProvenance` searches the current task's real tool results by `tool_call_id` or `tool_name`. A successful match stores the actual result ID, tool name, and call ID and sets `ToolVerified = true`. If both identifiers are omitted, the most recent available result from the current task is used.
3. `InferProofTypes` derives `tool_output`, `http_exchange`, `artifact`, and `state_change` from tool metadata, HTTP content, artifacts, and state changes. A model-authored summary alone does not create these proof types.
4. `BroadcastEvidence` first writes the raw Session Evidence. `DefaultRegistry().Apply` then attempts the state update.
5. If the graph update fails, the raw Evidence remains stored, while the action returns the update error.
6. After a successful graph change, a rendered state summary is written back as Session Evidence with the fixed ID `eghtp.pentest-state`.

This order keeps the original request/response or tool output as the source record and treats the graph as a derived, queryable projection.

### 3. Atomic merge and invalidation

`Store.Apply` uses a lock-protected clone-validate-merge-commit sequence. It rejects an empty Evidence ID, clones the current graph, normalizes node types and aliases, checks edge endpoints and statuses, and commits only when the entire delta is valid. A failed delta therefore cannot leave a partially updated graph.

Objects merge by stable ID. Names and attributes are updated, while old and new `EvidenceIDs` accumulate without duplicates. An invalidated object is retained rather than deleted, so its history and invalidation source remain visible; positive Evidence can make it active again.

`Registry` selects state by persistent session ID, then runtime ID, then `default`. Tasks in the same session share the same graph, while different sessions are isolated.

### 4. Bounded state projection

`RenderPrompt` emits only active objects, sorts node types, IDs, attributes, and edges deterministically, and retains each item's Evidence IDs. The combined node and edge limit defaults to 40 entries. Invalidated objects appear only as counts. This bounded projection is placed in the session Evidence presented to later tasks; the full `Snapshot` remains available for direct inspection.

## Boundaries

- EGS does not automatically extract entities from every tool result. State changes occur only when `save_evidence` contains a valid `state_delta`.
- An Evidence ID establishes provenance, not semantic truth. Whether a source proves a task-specific conclusion is decided by the consumer of the state.
- The 40-item limit affects the prompt projection, not the stored graph.
- The current registry is in memory. Snapshot serialization exists, but automatic cross-process recovery is not part of this implementation.
