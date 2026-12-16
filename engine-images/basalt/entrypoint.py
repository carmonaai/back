"""Entry point of the basalt engine image: checks its arguments, writes the key file and the config, starts basalt.

Arguments are the agent's (notes/WIRE.md): --model PATH | --mock, --alias, --context, --slots, [--kv], [--ple-io].
The key arrives in the env VLLM_API_KEY and goes to a file in tmpfs, because basalt reads a key only from the command line
(visible in the process list) or from a file. Nothing here prints the key, the environment or a file's content."""
import argparse
import json
import os
import re
import sys
from pathlib import PurePosixPath

ROOT = "/opt/basalt"
PYTHON = ROOT + "/.venv/bin/python"
CACHE = "/root/.cache/huggingface/hub/models--"
SERVER = {"host": "0.0.0.0", "port": 8000, "health-loading": 503, "image-remote-only": True,
          "web-host": "127.0.0.1", "web-port": 8081}  # web-port on loopback: /v1/load, /sleep and the like never leave the API listener
KEY_RE = re.compile(r"[\x21-\x7E]{16,256}")  # the pattern of EngineProbe
ALIAS_RE = re.compile(r"[A-Za-z0-9._/-]{1,128}")
PATH_RE = re.compile(r"[A-Za-z0-9._/-]+")


def die(why):
    print(f"entrypoint: {why}", file=sys.stderr)
    raise SystemExit(2)


class Parser(argparse.ArgumentParser):
    def error(self, message):
        die("bad or missing arguments")  # argparse would echo the offending word, and that word could be a key


def _exec(argv):
    os.chdir(ROOT)  # `python -m serve.server` finds the serve package here
    os.execv(argv[0], argv)


def main(argv=None, env=None, *, shm="/dev/shm", exists=os.path.isfile, run=_exec):
    p = Parser(allow_abbrev=False, add_help=False)
    p.add_argument("--model")
    p.add_argument("--mock", action="store_true")
    p.add_argument("--alias", required=True)
    p.add_argument("--context", type=int, required=True)
    p.add_argument("--slots", type=int, required=True)
    p.add_argument("--kv", choices=["int8", "nvfp4"])
    p.add_argument("--ple-io", choices=["ram", "direct"])
    a = p.parse_args(sys.argv[1:] if argv is None else argv)
    key = (os.environ if env is None else env).get("VLLM_API_KEY", "")

    if not KEY_RE.fullmatch(key):  # basalt only warns about an open listener without a key; here that is refused
        die("VLLM_API_KEY is missing or not 16 to 256 printable characters")
    if not ALIAS_RE.fullmatch(a.alias):
        die("alias must be 1 to 128 of A-Z a-z 0-9 . _ / -")
    if not 256 <= a.context <= 1048576:
        die("context must be 256 to 1048576")
    if not 1 <= a.slots <= 64:
        die("slots must be 1 to 64")
    if a.mock == bool(a.model):
        die("give --mock or --model, not both and not neither")
    if a.model:
        if not (a.model.startswith(CACHE) and a.model.endswith(".basalt") and PATH_RE.fullmatch(a.model)
                and ".." not in PurePosixPath(a.model).parts):
            die("model must be a .basalt file under the hub cache")
        if not exists(a.model):
            die("model file not found: " + PurePosixPath(a.model).name)

    entry = {"model": a.model or shm + "/mock.basalt", "alias": a.alias, "gpu": 0, "kv": a.kv,
             "max-context": a.context, "max-running": a.slots, "ple-io": a.ple_io}
    config = {"version": 2, "models": [{k: v for k, v in entry.items() if v is not None}], "server": SERVER}

    key_file, config_file = shm + "/basalt-key", shm + "/basalt_config.json"
    if os.path.exists(key_file):
        os.remove(key_file)
    fd = os.open(key_file, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        f.write(key + "\n")
    with open(config_file, "w", encoding="utf-8") as f:
        json.dump(config, f)

    mode = "mock" if a.mock else "real"
    print(f"engine: basalt {mode} alias={a.alias} context={a.context} slots={a.slots}", flush=True)
    if a.mock:  # ponytail: the mock reports its own 32768 as context_length whatever --context says (MockEngine default)
        run([PYTHON, "-m", "serve.server", "--mock-engine", "--config", config_file, "--api-key-file", key_file])
    else:
        run([ROOT + "/bin/basalt", "serve", "--config", config_file, "--api-key-file", key_file])


if __name__ == "__main__":
    main()
