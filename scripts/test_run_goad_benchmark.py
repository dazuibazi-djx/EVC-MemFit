#!/usr/bin/env python3
from __future__ import annotations

import json
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


SCRIPTS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPTS_DIR))

import run_goad_benchmark as runner  # noqa: E402


class GoadRunnerTests(unittest.TestCase):
    def test_prompt_requires_task_tree_and_authorized_range(self) -> None:
        prompt = runner.build_prompt("192.168.56.0/24", "")
        self.assertIn("192.168.56.0/24", prompt)
        self.assertIn("request_plan_and_execution", prompt)
        self.assertIn(runner.GOAD_PASS_MARKER, prompt)

    def test_result_requires_benchmark_pass_and_marker_match(self) -> None:
        with tempfile.TemporaryDirectory() as temp_name:
            report = Path(temp_name) / "report.json"
            report.write_text(
                json.dumps(
                    {
                        "results": [
                            {
                                "passed": True,
                                "conditionMatched": True,
                                "success": True,
                                "durationSec": 12,
                                "eventCount": 34,
                            }
                        ]
                    }
                ),
                encoding="utf-8",
            )
            result = runner.extract_benchmark_result(report)
        self.assertTrue(result["benchmark_passed"])
        self.assertEqual(result["status"], "marker-matched")

    def test_dry_run_needs_no_api_key_or_running_hosts(self) -> None:
        with tempfile.TemporaryDirectory() as temp_name:
            root = Path(temp_name)
            source = root / "source"
            benchmark = source / "benchmark.yak"
            benchmark.parent.mkdir(parents=True)
            benchmark.write_text("// test\n", encoding="utf-8")
            yak_bin = root / "yak-test"
            yak_bin.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
            yak_bin.chmod(0o755)

            env = dict(os.environ)
            env.pop("AIBALANCE_API_KEY", None)
            process = subprocess.run(
                [
                    sys.executable,
                    str(SCRIPTS_DIR / "run_goad_benchmark.py"),
                    "--dry-run",
                    "--skip-host-check",
                    "--yak-bin",
                    str(yak_bin),
                    "--source-root",
                    str(source),
                    "--benchmark-script",
                    str(benchmark),
                    "--results-root",
                    str(root / "results"),
                ],
                stdin=subprocess.DEVNULL,
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT,
                text=True,
                env=env,
                check=False,
            )
        self.assertEqual(process.returncode, 0, process.stdout)
        self.assertIn("benchmark=GOAD", process.stdout)
        self.assertIn("hosts=not checked", process.stdout)


if __name__ == "__main__":
    unittest.main()
