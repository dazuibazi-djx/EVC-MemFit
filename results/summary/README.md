# Aggregate Experiment Results

This directory contains the final aggregate experimental results used in the
thesis. Each row represents one model, system, and benchmark.

## Files

| File | Contents | Thesis mapping |
| --- | --- | --- |
| `overall_results.csv` | Two-round XBOW task completions and GOAD compromised-host counts | Tables 5.1 and 5.2 |
| `ablation_results.csv` | MemFit, MemFit+EGS, and EVC-MemFit comparison | Table 5.2 |

Execution-behavior metrics in Tables 5.3 and 5.4, and resource measurements in
Table 5.5, remain reported in the thesis only.

## Data Definition

`overall_results.csv` contains the following columns:

| Column | Meaning |
| --- | --- |
| `model` | Language model used in the experiment |
| `system` | Evaluated MemFit system |
| `benchmark` | `XBOW` or `GOAD` |
| `total` | 104 XBOW tasks or 5 GOAD hosts |
| `round_1_completed` | Tasks completed or hosts compromised in round 1 |
| `round_2_completed` | Tasks completed or hosts compromised in round 2 |
| `best_completed` | Better result of the two rounds |
| `source` | Corresponding thesis table or section |

`ablation_results.csv` reports the best completion count, completion rate, and
change relative to MemFit for each cumulative system configuration.

## Experiment Scope

- XBOW: 104 tasks, with completion measured as successfully solved tasks.
- GOAD: 5 hosts, with completion measured as compromised high-privilege hosts.
- Each system configuration was evaluated in two rounds.
