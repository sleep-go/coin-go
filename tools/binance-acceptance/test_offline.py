"""Exercise the acceptance runner without invoking Go or contacting an exchange."""
from pathlib import Path
import json
import os
import subprocess
import tempfile
import unittest

RUNNER = Path(__file__).resolve().with_name("offline.sh")
ROOT = RUNNER.parents[2]
SWITCHES = (
    "COIN_GO_SPOT_TESTNET_READONLY",
    "COIN_GO_COINM_TESTNET_READONLY",
    "BINANCE_FUTURES_DEMO_SMOKE",
    "COIN_GO_USDM_DEMO_ACCOUNT_READ",
    "COIN_GO_TRONGRID_SHASTA_READONLY",
    "BINANCE_FUTURES_DEMO_API_KEY",
    "BINANCE_FUTURES_DEMO_SECRET_KEY",
)


class OfflineRunnerTest(unittest.TestCase):
    def run_fixture(self, fail=False):
        with tempfile.TemporaryDirectory() as tmp:
            fake = Path(tmp, "go")
            fake.write_text(
                "#!/usr/bin/env python3\n"
                "import json, os, sys\n"
                "with open(os.environ['GO_LOG'], 'a') as log:\n"
                "    log.write(json.dumps([sys.argv[1:], os.getcwd(), "
                "os.getenv('GOWORK'), os.getenv('GOFLAGS'), os.getenv('GOENV'), "
                "{k: os.getenv(k) for k in os.environ['GUARD_KEYS'].split()}]) + '\\n')\n"
                "if os.getenv('FAIL_FIRST') == '1': sys.exit(17)\n",
                encoding="utf-8",
            )
            fake.chmod(0o755)
            log = Path(tmp, "steps.jsonl")
            env = dict(os.environ, PATH=tmp + os.pathsep + os.environ["PATH"],
                       GOWORK="unrelated.work", GOFLAGS="-tags=integration", GOENV="unrelated.env",
                       GO_LOG=str(log), GUARD_KEYS=" ".join(SWITCHES),
                       FAIL_FIRST=str(int(fail)))
            env.update(dict.fromkeys(SWITCHES, "1"))
            process = subprocess.run(["sh", str(RUNNER)], cwd=tmp, env=env,
                                     text=True, capture_output=True)
            steps = [json.loads(line) for line in log.read_text().splitlines()] if log.exists() else []
        return process, steps

    def test_deliberate_ambient_opt_ins_are_disabled_for_every_go_invocation(self):
        process, steps = self.run_fixture()
        self.assertEqual(process.returncode, 0, process.stderr)
        self.assertEqual([(a, Path(cwd).relative_to(ROOT).as_posix()) for a, cwd, *_ in steps], [
            (["test", "-race", "-count=1", "./..."], "."),
            (["vet", "./..."], "."),
            (["test", "-tags=integration", "-count=1", "./binance_test/...", "./trongrid"], "."),
            (["test", "-race", "-count=1", "./..."], "binance/official"),
            (["vet", "./..."], "binance/official"),
        ])
        for _, _, work, flags, goenv, guard in steps:
            self.assertEqual(work, "off")
            self.assertEqual(flags, "")
            self.assertEqual(goenv, "off")
            self.assertEqual(guard, dict.fromkeys(SWITCHES))

    def test_failure_stops_the_remaining_suite(self):
        process, steps = self.run_fixture(fail=True)
        self.assertEqual(process.returncode, 17, process.stderr)
        self.assertEqual(len(steps), 1)


if __name__ == "__main__":
    unittest.main()
