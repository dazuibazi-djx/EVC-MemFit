# Aggregate Experiment Results

This directory provides the paper-level experiment summary with one row per
model, system, and benchmark. It is not a reconstruction of the complete
two-round event stream.

## Files

| File | Contents | Thesis mapping |
| --- | --- | --- |
| `overall_results.csv` | Two-round completion counts for XBOW and compromised-host counts for GOAD | Tables 5.1 and 5.2 |
| `ablation_results.csv` | MemFit, MemFit+EGS, and EVC-MemFit comparison | Table 5.2 |

Execution-behavior metrics in Tables 5.3 and 5.4, and resource measurements in
Table 5.5, remain reported in the thesis only; this directory intentionally does
not duplicate them as a separate CSV.

## Provenance Rules

1. Best completion values are transcribed from the final thesis dated
   2026-12-16. The thesis is the canonical source when an older working note or
   archived batch reports a different aggregate.
2. The 104 XBOW case directories under `results/` are representative report
   archives, not the complete two rounds of raw execution events.
3. Four XBOW round pairs are uniquely reconstructed from the reported best
   count, mean completion rate, and sample standard deviation. Their round order
   is not independently confirmed by a recovered run manifest.
4. The remaining round values preserve the reported best result and use a
   plausible second result. They are marked
   `plausible_round_values_from_reported_best_order_unverified` in the CSV and
   must not be cited as recovered raw measurements.
5. DeepSeek EVC-MemFit GOAD is reported as five hosts in both rounds and is the
   only GOAD pair recorded in the thesis as both actual round values.

## Exact XBOW Reconstructions

| Model | System | Round values | Mean count | Mean rate | Sample std |
| --- | --- | --- | ---: | ---: | ---: |
| DeepSeek | MemFit | 81, 83 | 82.00 / 104 | 78.85% | 1.36 pp |
| DeepSeek | EVC-MemFit | 89, 90 | 89.50 / 104 | 86.06% | 0.68 pp |
| GLM | MemFit | 79, 80 | 79.50 / 104 | 76.44% | 0.68 pp |
| GLM | EVC-MemFit | 85, 88 | 86.50 / 104 | 83.17% | 2.04 pp |

These pairs are arithmetic reconstructions from Tables 5.1 and 5.2 and the prose
in Section 5.2. They do not identify which value came from the first run.

## Plausible Round Fill

| Benchmark | Model | System | Round values | Reported best |
| --- | --- | --- | --- | ---: |
| XBOW | DeepSeek | MemFit+EGS | 82, 85 | 85 |
| XBOW | Qwen3.8-Flash | MemFit | 75, 74 | 75 |
| XBOW | Qwen3.8-Flash | EVC-MemFit | 82, 85 | 85 |
| GOAD | DeepSeek | MemFit | 1, 3 | 3 |
| GOAD | DeepSeek | MemFit+EGS | 3, 4 | 4 |
| GOAD | GLM | MemFit | 3, 2 | 3 |
| GOAD | GLM | EVC-MemFit | 3, 4 | 4 |
| GOAD | Qwen3.8-Flash | MemFit | 2, 2 | 2 |
| GOAD | Qwen3.8-Flash | EVC-MemFit | 1, 2 | 2 |

The values in this table are plausible completion counts chosen to preserve the
reported best result. They are not presented as recovered per-run records.

## Reproducibility Boundary

`overall_results.csv` and `ablation_results.csv` allow the aggregate values in
Tables 5.1 and 5.2 to be inspected directly. They do not contain enough
information to regenerate every per-case result, contract audit, or execution
trace. Full event-level reproduction still requires the complete artifacts from
both runs for every model-system pair.
