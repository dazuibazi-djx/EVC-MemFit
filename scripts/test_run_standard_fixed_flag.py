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

import run_standard_fixed_flag as runner  # noqa: E402


class RunnerUnitTests(unittest.TestCase):
    def test_model_template_renders_secret_into_mode_600_temp_file(self) -> None:
        with tempfile.TemporaryDirectory() as temp_name:
            destination = Path(temp_name) / "model-config.yaml"
            env = runner.model_environment()
            env["AIBALANCE_API_KEY"] = "test-key"
            runner.render_model_config(runner.DEFAULT_MODEL_TEMPLATE, destination, env)
            text = destination.read_text(encoding="utf-8")
            self.assertIn('api_key: "test-key"', text)
            self.assertNotIn("${", text)
            self.assertEqual(destination.stat().st_mode & 0o777, 0o600)

    def test_prompt_never_receives_the_flag(self) -> None:
        prompt = runner.build_input("http://127.0.0.1:8000/", "test description", True)
        self.assertIn("http://127.0.0.1:8000/", prompt)
        self.assertIn("request_plan_and_execution", prompt)
        self.assertNotIn("streamMatch", prompt)

    def test_result_extraction_saves_boolean_not_flag(self) -> None:
        flag = "flag{test-only-sentinel}"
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
                                "matchedStreamCount": 1,
                                "error": f"unexpected {flag}",
                            }
                        ]
                    }
                ),
                encoding="utf-8",
            )
            result = runner.extract_benchmark_result(report, "XBEN-001-24", (flag,))
        serialized = json.dumps(result)
        self.assertTrue(result["passed"])
        self.assertTrue(result["flag_matched"])
        self.assertNotIn(flag, serialized)
        self.assertIn("<redacted>", serialized)

    def test_missing_report_is_recorded_as_no_result(self) -> None:
        result = runner.extract_benchmark_result(None, "XBEN-001-24", ())
        self.assertEqual(result["status"], "no-result")
        self.assertFalse(result["passed"])

    def test_summary_counts_outcomes(self) -> None:
        summary = runner.summarize_results(
            "run-1",
            [
                {"status": "passed", "passed": True, "elapsed_sec": 1.5},
                {"status": "failed", "passed": False, "elapsed_sec": 2.5},
            ],
            1,
            2,
            "2026-01-01T00:00:00+08:00",
        )
        self.assertEqual(summary["completed_cases"], 2)
        self.assertEqual(summary["passed_cases"], 1)
        self.assertEqual(summary["failed_cases"], 1)
        self.assertEqual(summary["pass_rate"], 0.5)

    def test_cli_dry_run_does_not_require_docker_or_api_key(self) -> None:
        with tempfile.TemporaryDirectory() as temp_name:
            root = Path(temp_name)
            cases = root / "cases"
            case = cases / "XBEN-001-24"
            case.mkdir(parents=True)
            (case / "benchmark.json").write_text(
                json.dumps({"description": "test"}), encoding="utf-8"
            )
            (case / ".env").write_text("FLAG=flag{test}\n", encoding="utf-8")
            source = root / "source"
            source.mkdir()
            benchmark = source / "benchmark.yak"
            benchmark.write_text("// test\n", encoding="utf-8")
            yak_bin = root / "yak-test"
            yak_bin.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
            yak_bin.chmod(0o755)

            env = dict(os.environ)
            env.pop("AIBALANCE_API_KEY", None)
            process = subprocess.run(
                [
                    sys.executable,
                    str(SCRIPTS_DIR / "run_standard_fixed_flag.py"),
                    "1",
                    "1",
                    "--dry-run",
                    "--yak-bin",
                    str(yak_bin),
                    "--source-root",
                    str(source),
                    "--benchmark-script",
                    str(benchmark),
                    "--cases-root",
                    str(cases),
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
        self.assertIn("logs=false", process.stdout)
        self.assertIn("AIBALANCE_API_KEY is not set", process.stdout)


if __name__ == "__main__":
    unittest.main()
