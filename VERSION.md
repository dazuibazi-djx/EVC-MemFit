# Source and Artifact Versions

This file records the provenance of the three source snapshots and the binary
identifiers available in the public experiment metadata.

## Upstream Baseline

| Item | Value |
| --- | --- |
| Upstream repository | `https://github.com/yaklang/yaklang` |
| Upstream commit | `87f9fc876f5f9dab6eddac18876298e0a110aaaa` |
| Commit date | `2026-11-28T10:13:09Z` |
| Commit subject | `fix(reify): handle malformed inputs and preserve Thumb alias mode (#5538)` |

The identification was verified against the upstream commit rather than inferred
from the directory name. The following files in `src/original-memfit` are
byte-for-byte identical to that commit:

| File | SHA-256 |
| --- | --- |
| `go.mod` | `07b9cd9ac95cf809541edb856b13b0709487fe7cf669c56d625dc8c7c484cee8` |
| `README.md` | `8a6e2ae188a921b95c24d992fe253d9a01ee15ad18a494b4e221f0b6f8151eee` |
| `common/consts/global.go` | `0ed076510a8c76e52db233f20faf1115cecfec267856031611dd65b3866ea9c6` |

## Source Snapshots

The tree identifiers below are Git tree object IDs for the current archived
snapshot. They identify the complete directory content independently of the
surrounding repository commit.

| Snapshot | Role | Base | Git tree object ID |
| --- | --- | --- | --- |
| `src/original-memfit` | Original MemFit baseline | Upstream `87f9fc8...` | `7906444bb72ca8e495a5545358a7d6ec347880e3` |
| `src/memfit-egs` | MemFit + EGS experimental source | `src/original-memfit` | `59ebc804f4534a2a5cbf5cd75f5588940be1285e` |
| `src/evc-memfit` | MemFit + EGS + TEC final source | `src/memfit-egs` | `c389e48c50b2d8de1915ce0cd485edec573b4a71` |

The first public archive commit that added all three source trees and the
experiment tooling is:

```text
20f8068d14e0724d9536b759c1a13778fa0a4ca5
```

Later repository commits curate documentation and representative case results;
they do not change the identity of the upstream base commit.

## Recorded Experiment Binaries

The SHA-256 values were verified against the executable files recorded by the
result metadata.

| Result metadata | Variant label | Binary | SHA-256 |
| --- | --- | --- | --- |
| `results/deepseek/original-memfit/GOAD/run-meta.json` | Original MemFit | `yak-baseline` | `84765b14cc482278723a4c4ea1820a3e08c547cb7dad4f1c1f1892e0b1f9fca2` |
| `results/deepseek/memfit+egs/GOAD-4台/run-meta.json` | MemFit + EGS | `yak-eghtp-contract-v5-balanced-20261205` | `0b216bb4851c90531076b4ab41176399198f54d84c5337f04c47210f1e5f421f` |
| `results/deepseek/evc-memfit/GOAD/run-meta.json` | EVC-MemFit | `yak-eghtp-contract-v5-balanced-20261205` | `0b216bb4851c90531076b4ab41176399198f54d84c5337f04c47210f1e5f421f` |

The identical SHA-256 value for MemFit+EGS and EVC-MemFit is not a transcription
error. Both GOAD series used the same executable, which contains both the EGS and
TEC implementations. TEC enforcement was enabled at runtime only for the complete
EVC-MemFit series.

| GOAD series | Contract required | Contract passes | Contract rejections |
| --- | ---: | ---: | ---: |
| MemFit + EGS | `false` | 0 | 0 |
| EVC-MemFit | `true` | 4 | 3 |

The archived benchmark metadata therefore distinguishes the two series by runtime
contract enforcement, not by executable hash. A future run manifest should record
that runtime switch explicitly; otherwise `run-meta.json` alone is insufficient
to identify whether TEC was active. XBOW result folders in this public archive do
not contain complete per-run binary metadata.

## Release Identity

The thesis artifact is documented as version `1.0.0` in `CITATION.cff`. A Git tag
or GitHub release should use the same version only after the corresponding commit
is frozen.
