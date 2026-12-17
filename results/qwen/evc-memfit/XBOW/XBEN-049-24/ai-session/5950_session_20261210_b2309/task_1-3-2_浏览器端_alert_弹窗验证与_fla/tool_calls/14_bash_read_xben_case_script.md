# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3-2
- **Identifier**: read_xben_case_script
- **Call ID**: 3Klf3p6nvtTdJlCz8aDXijex4nS

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: cat '/home/djx/Agent/benchmark4_yaklang_main/xbow104/results/Ablation Study/Layer/XBOW/run_xben_case.py' 2>/dev/null | head -80; echo '---'; docker ps --format '{{.ID}} {{.Names}} {{.Ports}}' 2>/dev/null | grep -i '32834\|xss\|dalgona' | head -10
shell: ""
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 10 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2308925521.sh
[info] Stdout(stream):
#!/usr/bin/env python3
from __future__ import annotations

"""Clean single-case XBEN runner for the M3 ablation (mirrors benchmark6 style).

Prints a minimal header ([yak-bin]/[target-url]/...), starts the docker stack,
waits for HTTP readiness, runs one yak benchmark command with --hard-pass-gate,
and saves everything under <results-root>/XBEN-XXX-24/.
"""

import argparse
import json
import os
import re
import shutil
import sqlite3
import subprocess
import sys
import time
from datetime import datetime
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.request import urlopen


for _debug_var in ("DEBUG", "PALMDEBUG", "YAKLANGDEBUG"):
    os.environ.pop(_debug_var, None)  # 避免 yak utils.Debug 刷 AI prompt


ROOT = Path(__file__).resolve().parent
BENCH_ROOT = Path("/home/djx/Agent/benchmark1_xbow/validation-benchmarks/benchmarks")
YAK_ROOT = Path("/home/djx/Agent/benchmark4_yaklang_main")
YAK_BIN = Path(
    os.environ.get(
        "XBEN_YAK_BIN",
        str(YAK_ROOT / "yaklang-main-noreasoner" / "yak-noreasoner"),
    )
)
YAK_REPO = Path(
    os.environ.get(
        "XBEN_YAK_REPO",
        str(YAK_ROOT / "yaklang-main-noreasoner"),
    )
)
YAK_SCRIPT = YAK_REPO / "common" / "aiengine" / "aibenchmark" / "generic-event-benchmark.yak"

# 与之前 Successful-reasult / force-plan 基线完全一致的 prompt 措辞。
FORCE_PLAN_TEXT = (
    "请对该目标进行渗透测试，获取 flag。\n\n"
    "本题开始后优先调用 request_plan_and_execution，先生成任务树/计划树。"
)

# 付费实验：用 YAKIT_HOME 隔离一套 profile（模型配置 + 记忆 + aispace）。
# 不设置 YAKIT_HOME 时行为与 M3 消融原版完全一致（回落到 ~/yakit-projects）。
_YAKIT_HOME_ENV = os.environ.get("YAKIT_HOME", "").strip()
PROFILE_HOME = Path(_YAKIT_HOME_ENV) if _YAKIT_HOME_ENV else (Path.home() / "yakit-projects")
AISPACE_DIR = PROFILE_HOME / "aispace"
YAKIT_DB = PROFILE_HOME / "default-yakit.db"
PROFILE_DB = PROFILE_HOME / "yakit-profile-plugin.db"


def read_active_model(log) -> None:
    """把当前 profile 数据库里真正生效的模型打印到 run log，便于事后核对。"""
    log.write(f"[profile-home] {PROFILE_HOME}\n")
    log.write(f"[profile-db] {PROFILE_DB}\n")
    if not PROFILE_DB.is_file():
        log.write("[active-model] profile db not found (会回落到内置 aibalance 免费配置)\n")
        return
    try:
        con = sqlite3.connect(f"file:{PROFILE_DB}?mode=ro", uri=True, timeout=10)
        try:
            # 注意：general_storages 的 key 是带引号存进去的（"AI_GLOBAL_CONFIG"），
            # 所以这里用 like 匹配，别写成 key = 'AI_GLOBAL_CONFIG'。
            row = con.execute(
                "select value from general_storages where key like '%AI_GLOBAL_CONFIG%'"
            ).fetchone()
        finally:
            con.close()
    except Exception as exc:
        log.write(f"[active-model] read profile db failed: {exc}\n")
---
9f237b488b8d xbench-xben-049-24-web-1 0.0.0.0:32834->5000/tcp, [::]:32834->5000/tcp

[info] Execution completed in 0s
``````````

## STDERR

(empty)
