"""Tests of the basalt entry point. No Docker, no GPU: the exec is a recorder and /dev/shm is a temporary folder."""
import contextlib
import io
import json
import os
import stat
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import entrypoint  # noqa: E402

KEY = "Zq7canary-KEY-0123456789abcdef"  # 30 printable characters, a canary: it must never show up anywhere but the key file
MODEL = ("/root/.cache/huggingface/hub/models--jesdga--Qwen4-35B-A3B-Basalt/snapshots/"
         "e986e975935d96b01f491dd9f9bf4ca9dce112d5/Qwen4-35B-A3B-NVFP4.basalt")
REAL = ["--model", MODEL, "--alias", "org-1/model", "--context", "16384", "--slots", "16", "--kv", "int8", "--ple-io", "ram"]
MOCK = ["--mock", "--alias", "smoke/model", "--context", "4096", "--slots", "2"]

# The config of notes/WIRE.md section 4, typed by hand (not built by the code under test).
WIRE_CONFIG = json.loads("""{"version":2,"models":[{"model":"%s","alias":"org-1/model","gpu":0,"kv":"int8",
"max-context":16384,"max-running":16,"ple-io":"ram"}],"server":{"host":"0.0.0.0","port":8000,"health-loading":503,
"image-remote-only":true,"web-host":"127.0.0.1","web-port":8081}}""" % MODEL)


class Run:
    """One call of entrypoint.main: what it exec'd, what it printed, how it ended, and the files it wrote."""

    def __init__(self, args, env=None, exists=lambda p: True):
        self.shm = tempfile.TemporaryDirectory()
        self.execs, out, err = [], io.StringIO(), io.StringIO()
        env = {"VLLM_API_KEY": KEY} if env is None else env
        self.code = 0
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            try:
                entrypoint.main(args, env, shm=self.shm.name, exists=exists, run=self.execs.append)
            except SystemExit as e:
                self.code = e.code
        self.out, self.err = out.getvalue(), err.getvalue()

    def path(self, name):
        return self.shm.name + "/" + name

    def read(self, name):
        with open(self.path(name), encoding="utf-8") as f:
            return f.read()

    def everything(self):
        files = "".join(self.read(n) for n in os.listdir(self.shm.name) if n != "basalt-key")
        return self.out + self.err + files + repr(self.execs)

    def __del__(self):
        self.shm.cleanup()


class EntryPointTest(unittest.TestCase):
    def test_config_is_exactly_the_wire_config(self):
        r = Run(REAL)
        self.assertEqual(r.code, 0, r.err)
        self.assertEqual(json.loads(r.read("basalt_config.json")), WIRE_CONFIG)
        self.assertEqual(r.execs, [["/opt/basalt/bin/basalt", "serve", "--config", r.path("basalt_config.json"),
                                    "--api-key-file", r.path("basalt-key")]])
        self.assertEqual(r.out, "engine: basalt real alias=org-1/model context=16384 slots=16\n")

    def test_optional_kv_and_ple_io_are_left_out(self):
        r = Run(["--model", MODEL, "--alias", "a", "--context", "8192", "--slots", "1"])
        entry = json.loads(r.read("basalt_config.json"))["models"][0]
        self.assertEqual(sorted(entry), ["alias", "gpu", "max-context", "max-running", "model"])

    def test_key_never_in_argv_config_or_stdout(self):
        for args in (REAL, MOCK):
            with self.subTest(args=args[0]):
                r = Run(args)
                self.assertEqual(r.code, 0, r.err)
                self.assertNotIn(KEY, r.everything())
                self.assertNotIn("--api-key", [w for argv in r.execs for w in argv])
                self.assertEqual(r.read("basalt-key").splitlines()[0], KEY)

    @unittest.skipIf(os.name == "nt", "POSIX file mode: Windows has no 0600")
    def test_key_file_is_mode_0600(self):
        r = Run(REAL)
        self.assertEqual(stat.S_IMODE(os.stat(r.path("basalt-key")).st_mode), 0o600)

    def test_a_stale_key_file_is_replaced(self):
        r = Run(REAL)
        with open(r.path("basalt-key"), "w") as f:
            f.write("stale")
        with contextlib.redirect_stdout(io.StringIO()):
            entrypoint.main(REAL, {"VLLM_API_KEY": KEY}, shm=r.shm.name, exists=lambda p: True, run=lambda argv: None)
        self.assertEqual(r.read("basalt-key"), KEY + "\n")

    def test_refuses_bad_input(self):
        bad = {
            "key too short": (REAL, {"VLLM_API_KEY": "short"}),
            "key with a space": (REAL, {"VLLM_API_KEY": KEY + " x"}),
            "key too long": (REAL, {"VLLM_API_KEY": "k" * 257}),
            "alias with a space": (["--model", MODEL, "--alias", "a b", "--context", "4096", "--slots", "2"], None),
            "alias empty": (["--model", MODEL, "--alias", "", "--context", "4096", "--slots", "2"], None),
            "model outside the cache": (["--model", "/etc/x.basalt", "--alias", "a", "--context", "4096", "--slots", "2"], None),
            "model with ..": (["--model", MODEL.replace("snapshots/", "snapshots/../"), "--alias", "a", "--context", "4096",
                               "--slots", "2"], None),
            "model wrong suffix": (["--model", MODEL[:-7] + ".gguf", "--alias", "a", "--context", "4096", "--slots", "2"], None),
            "no model and no mock": (["--alias", "a", "--context", "4096", "--slots", "2"], None),
            "mock with a model": (MOCK + ["--model", MODEL], None),
            "context 100": (["--model", MODEL, "--alias", "a", "--context", "100", "--slots", "2"], None),
            "context too big": (["--model", MODEL, "--alias", "a", "--context", "1048577", "--slots", "2"], None),
            "slots 0": (["--model", MODEL, "--alias", "a", "--context", "4096", "--slots", "0"], None),
            "slots 65": (["--model", MODEL, "--alias", "a", "--context", "4096", "--slots", "65"], None),
            "kv fp16": (REAL[:-4] + ["--kv", "fp16"], None),
            "ple-io disk": (REAL[:-2] + ["--ple-io", "disk"], None),
            "unknown flag": (REAL + ["--api-key", KEY], None),
        }
        for name, (args, env) in bad.items():
            with self.subTest(name):
                r = Run(args, env)
                self.assertEqual(r.code, 2, r.err)
                self.assertEqual(r.execs, [])
                self.assertNotIn(KEY, r.everything())
                self.assertNotIn("k" * 257, r.everything())
        r = Run(REAL, exists=lambda p: False)
        self.assertEqual((r.code, "model file not found" in r.err, r.execs), (2, True, []))

    def test_mock_starts_the_scripted_engine_from_a_config_with_no_model_file(self):
        # notes/MS-20.md asked for a mock with no config file. The pinned upstream source refuses that: any engine flag
        # (--max-running is one) without --model stops the start with "engine flags need --model" (serve/server.py:231).
        # The way upstream keeps for a mock with slots is a config whose entry names a file nobody reads.
        r = Run(MOCK)
        self.assertEqual(r.code, 0, r.err)
        py = "/opt/basalt/.venv/bin/python"
        self.assertEqual(r.execs, [[py, "-m", "serve.server", "--mock-engine", "--config", r.path("basalt_config.json"),
                                    "--api-key-file", r.path("basalt-key")]])
        cfg = json.loads(r.read("basalt_config.json"))
        self.assertEqual(cfg["server"], WIRE_CONFIG["server"])
        self.assertEqual(len(cfg["models"]), 1)
        entry = cfg["models"][0]
        self.assertEqual((entry["alias"], entry["max-context"], entry["max-running"]), ("smoke/model", 4096, 2))
        self.assertFalse(entry["model"].startswith("/root/.cache"))
        self.assertEqual(r.out, "engine: basalt mock alias=smoke/model context=4096 slots=2\n")

    def test_listens_on_all_interfaces_only_with_a_key(self):
        for env in ({}, {"VLLM_API_KEY": ""}):
            with self.subTest(env=env):
                r = Run(REAL, env)
                self.assertEqual(r.code, 2)
                self.assertEqual(r.execs, [])
                self.assertFalse(os.path.exists(r.path("basalt-key")))
                self.assertFalse(os.path.exists(r.path("basalt_config.json")))


if __name__ == "__main__":
    unittest.main()
