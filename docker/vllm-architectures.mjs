// usage: node docker/vllm-architectures.mjs <registry.py> <image> <tag> > api/deployment-service/src/main/resources/engine/vllm-<tag>-architectures.json
// Prints the architecture list of ONE approved vLLM image: the chat-capable architectures read from vllm/model_executor/models/registry.py at the
// image's git tag, as {"image", "source", "architectures": {name: "native" | "transformers"}}. Pooling, reward, classification, speculative-draft and
// transcription classes are left out. No network, no vLLM import. Run it by hand at each image change (a new pin in application.yaml needs a new file:
// ArchitectureListTest fails while the file's image and the pin differ); one list per image, never merged.
import fs from "node:fs";
const [registry, image, tag] = process.argv.slice(2);
if (!tag) { console.error("usage: node vllm-architectures.mjs <registry.py> <image> <tag>"); process.exit(2); }
const s = fs.readFileSync(registry, "utf8");
function block(name){const i=s.indexOf(`\n${name} = {`);if(i<0)return[];const j=s.indexOf("\n}\n",i);
  return [...s.slice(i,j).matchAll(/^    "([A-Za-z0-9_]+)": \(\s*"([^"]+)",\s*"([^"]+)"/gm)].map(m=>[m[1],m[3]]);}
const out={};
for(const [a] of [...block("_TEXT_GENERATION_MODELS"),...block("_MULTIMODAL_MODELS")]) out[a]="native";
for(const [a,c] of block("_TRANSFORMERS_SUPPORTED_MODELS")) if(/ForCausalLM$/.test(c)&&!out[a]) out[a]="transformers";
const k=Object.keys(out).sort(); const o={};k.forEach(x=>o[x]=out[x]);
console.error(k.length,"archs;",k.filter(x=>o[x]==="native").length,"native");
console.log(JSON.stringify({image,source:tag,architectures:o},null,1));
