// usage: node docker/llamacpp-architectures.mjs <llama-arch.cpp> <image> <tag> > api/deployment-service/src/main/resources/engine/llamacpp-<tag>-architectures.json
// Prints the architecture list of ONE approved llama.cpp image: the names of LLM_ARCH_NAMES in src/llama-arch.cpp at the image's tag, as
// {"image", "source", "architectures": {name: "native"}}, without the names that are no chat model. Dropped: clip and (unknown) (no model), every name
// with "bert" in it (embedding encoders), eagle3, dflash and gemma4-assistant (draft heads), qwen3tts, pockettts and kokoro (speech). No network, no
// llama.cpp build. Run it by hand at each image change; one list per image, never merged. ArchitectureListTest holds the image of the file against the pin.
import fs from "node:fs";
const [source, image, tag] = process.argv.slice(2);
if (!tag) { console.error("usage: node llamacpp-architectures.mjs <llama-arch.cpp> <image> <tag>"); process.exit(2); }
const DROP = new Set(["clip", "(unknown)", "eagle3", "dflash", "gemma4-assistant", "qwen3tts", "pockettts", "kokoro"]);
const s = fs.readFileSync(source, "utf8");
const from = s.indexOf("LLM_ARCH_NAMES = {");
const to = s.indexOf("\n};", from);
if (from < 0 || to < 0) { console.error("LLM_ARCH_NAMES not found"); process.exit(1); }
const names = [...s.slice(from, to).matchAll(/\{\s*LLM_ARCH_[A-Z0-9_]+,\s*"([^"]+)"\s*\}/g)].map(m => m[1])
  .filter(n => !DROP.has(n) && !n.includes("bert"));
const out = {};
[...new Set(names)].sort().forEach(n => { out[n] = "native"; });
console.error(Object.keys(out).length, "architectures of", names.length);
console.log(JSON.stringify({ image, source: tag, architectures: out }, null, 1));
