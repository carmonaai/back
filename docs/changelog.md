# What changed

**The rounds of work that landed on `main`, newest first, one short paragraph each.**

Dates are the dates of the commits on `main`. The reasons behind the large choices are in [Architecture decisions](decisions/index.md), and what is still missing is in [Known gaps](reference/gaps.md).

## 2027-01-02, speech to text

A registered model may have the task `transcription`, an engine of your own can be connected with it, and [`POST /v1/audio/transcriptions`](api/reference.md#post-v1audiotranscriptions) answers for it: one sound file of at most 25,000,000 bytes, with body bounds of its own at the gateway and in inference-service. The `UsageIngestionStalled` alert watches the route too. With `engine.transcription-models` on, off as shipped, a Whisper repository is [listed, looked up, fitted and launched by its name](services/catalog.md#speech-to-text-models). The machine agent passes the new call, takes `--dtype float16` for vLLM and keeps that engine's temporary files in memory, so [update it](operations/running.md#registering-a-model-while-the-stack-runs) before the backend.

## 2027-01-02, one download fetches further repositories

The [machine agent's download](operations/own-machine.md#the-download-routes) takes `also`, further repositories fetched by the same download: it is `DONE` after the last one, and the Hugging Face token goes to the picked repository only. [Update the agent](operations/own-machine.md#install-the-agent-on-the-machine) before the backend that sends it.

## 2027-01-02, more rerankers and embedding repositories run

The original Qwen3 reranker, GTE and more RoBERTa repositories run as [embedding or rerank models](services/catalog.md#embedding-and-rerank-models). The Qwen3 reranker takes no `truncate_prompt_tokens`, a reranker's window is at most 40,960 tokens and a usage event takes up to 50,000,000. [Update](operations/running.md#registering-a-model-while-the-stack-runs) the machine agent, model-service and inference-service before deployment-service.

## 2027-01-01, embedding and rerank models

A registered model may have the task `embedding` or `rerank` ([the model](services/model.md)), and an engine of your own can be connected as either. [`POST /v1/embeddings`](api/reference.md#post-v1embeddings) and [`POST /v1/rerank`](api/reference.md#post-v1rerank) answer for them; the machine agent passes both and takes `--runner pooling`, so update it before the backend. With `engine.pooling-models` on, off as shipped, such a model is [listed, looked up, fitted and launched by its repository](services/catalog.md#embedding-and-rerank-models), and registered only after its vectors or scores pass a check. A `.py` file in the root alone no longer refuses a repository.

## 2027-01-01, image models picked by name

With `engine.image-models-by-name` on, off as shipped, an image model is [listed, looked up, fitted and launched by its repository](services/catalog.md#image-models-by-name), plain Stable Diffusion repositories and F16 ones included. [`POST /v1/images/generations`](api/reference.md#post-v1imagesgenerations) takes two optional fields, `num_inference_steps` (1 to 50) and `guidance_scale` (0 to 20), handed to the engine under the same names; a call without them is sent as before. The machine agent takes `--dtype float16` and `--diffusion-load-format diffusers` for the image engine. The budget of a state is now judged by when a step was due, so a long picture check no longer fails another deployment ([a launch](services/deployment.md#a-launch)).

## 2027-01-01, GGUF side files, chat templates and refused models

A GGUF repository with adapters, projectors or drafts beside the model is [looked up by the model's own file](services/catalog.md#gguf-repositories), and no file is rented before its header says it is the model. A safetensors chat model needs a chat template, or it is refused before a machine is rented (a GGUF lookup asks for none); `any-to-any` is a chat model for Gemma 4 only, whose audio input is not served; and a search of the catalog lists refused models with their word only when asked, `refused=true` ([models](services/catalog.md#models)).

## 2027-01-01, the chat preset can be launched as the platform ships

The configuration now names the basalt engine image by digest ([`engine.images.basalt`](operations/configuration.md#deployment-service)), so a launch of the basalt [preset](services/catalog.md#presets) no longer ends in a bare 500. With the setting emptied the preset is answered as not startable (`soon`) and its launch is 422 `preset_not_startable`. A machine of your own still has to [allow that image](operations/own-machine.md#install-the-agent-on-the-machine).

## 2027-01-01, a preset lists only machines its launch takes

A [preset](services/catalog.md#presets) no longer names a rented machine that a launch of it would refuse with `rental_requirements`, such as one whose disk does not hold the model and the engine's image: `offerIds` and `startable` ask the [launch's tests of the machine](operations/rented-machines.md#the-gates-of-a-launch).

## 2027-01-01, a model stored in 32 bits runs in 16, and a second image preset

The fit rule counts the `F32` values that the hub counts in an unquantized safetensors model at 2 bytes instead of 4, as vLLM loads them by itself; the Gemma 2, Gemma 3 and GLM-4 families are still counted as stored ([models stored in 32 bits](services/catalog.md#models-stored-in-32-bits)). A lookup, a check and the [check before a change of model](api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check) answer `storedBits` 32 and `runBits` 16 for a model stored mostly in 32 bits. The [image preset](services/catalog.md#image-presets) `z-image-turbo` is now `available` beside `flux-2-klein-4b`, both listed only where `engine.images.omni` names the engine image. `z-image-turbo` runs on one card of more than 24 GiB, or on an RTX 3090, 3090 Ti or 4090 with 24.

## 2026-12-31, models that create images

A registered model has a `task`, `chat` or `image` ([the model](services/model.md)). An image model states no context window or maximum output, answers no chat request (400 `model_not_chat`) and is asked at [`POST /v1/images/generations`](api/reference.md#post-v1imagesgenerations): one picture for each request, a body of at most 32 KiB, one picture at a time for an organization, never retried, and nothing the engine wrote about a refusal is passed on; a chat model asked there is 400 `model_not_image`. `GET /v1/models` shows `task` on every model. The agent knows the engine kind `omni` (vLLM-Omni): its door passes the new route, it downloads no file ending in `.py`, it asks 85 GiB of free disk for that engine's image when a download names it, it requires `--default-sampling-params` for it, and its test stage fails on unformatted Go. Of the two [image presets](services/catalog.md#image-presets) none is listed until `engine.images.omni` names the engine image, and then only `flux-2-klein-4b`. An image deployment is ready after one picture and is stopped when idle by the engine's count of pictures; its speed is not measured, and it takes no change of model and no connect (`image_swap_refused`, `image_connect_refused`).

## 2026-12-31, more of a rented disk is counted

A launch at Lium counts for Docker 0.55 of the disk listed free, [`rental.docker-disk-share`](operations/rented-machines.md#the-disk-a-model-has-to-fit-in) (was 0.15), and the disk floor of every rented machine, `rental.min-disk-gb`, is 80 GiB (was 250). Whoever still names a rental image built before 2026-12-24 in `rental.agent-image` sets the share to 0.15.

## 2026-12-31, a loaded line says its file, and a wait with no answer ends

Each line of [`loadedModels`](api/reference-usage.md#deployments) now has `file`, the GGUF that ran, so that two files of one repository are told apart; lines written before are null. A [change of model](services/deployment.md#the-change-of-model) that gets no answer about the open batches for 10 minutes now ends `failed` with `batches_unreachable` and the old model goes on, where it waited with no limit; a count that is known is still waited for as long as it takes.
## 2026-12-31, marks of newer model families

The turn, role and tool marks of [newer model families](api/reference.md#control-strings-in-text), typed in a text, are neutralised as a control token is, for every model: the open and closing bar forms, any name between full-width bars and the written marks of families such as Gemma, Mistral, GLM and Nemotron.

## 2026-12-31, a model's files are read from resolve/

A [lookup, a check and a launch](services/catalog.md#reading-a-file-of-a-repository) read `config.json` and the tensor index from the hub's `resolve/` instead of `raw/`, which the hub limits as it does its web pages and can refuse for many minutes while `resolve/` answers. One redirect is followed, and the customer's token goes along only while it stays on the hub. A lookup of a safetensors model is now up to three hub requests.

## 2026-12-31, one large JSON body at a time, and picture marks in text

An instance of inference-service takes [one request body of more than 100,000 JSON values, names and brackets](services/inference-request-limits.md#the-size-limit) at a time; another that arrives meanwhile is `503 server_busy`. For a model that reads pictures, a string that marks a picture in its prompt, typed in a text, is [neutralised as a control token is](api/reference.md#pictures).
## 2026-12-31, 4-bit bitsandbytes copies can be launched

A [4-bit bitsandbytes copy](services/catalog.md#bitsandbytes-copies) is now served as stored, on a second vLLM image set by [`engine.bitsandbytes-image`](operations/configuration.md#deployment-service): the official 0.35.0 image with the add-on, chosen for these copies only; a change of model from one of them to another vLLM model keeps it, until a resume with new settings. Still refused: 8-bit, gpt-oss, and a copy whose `config.json` shows that a weight stored whole would be quantized at load. Such a copy runs on one card, without drafting or the cache in RAM. A machine of your own that is to serve one must [allow the second image](operations/own-machine.md#install-the-agent-on-the-machine); a change of model onto a machine that does not list it is `machine_too_old`, and the driver floor of 595 holds for both images. `docker/check-copies.sh` now fails when the add-on image is not built on the vLLM image the service launches.

## 2026-12-31, a model that reads pictures is launched with them

A [launch](services/catalog.md#what-a-launch-runs) or a change of model now serves pictures for a model that reads them: vLLM for safetensors with a `vision_config`, llama.cpp for a GGUF repository with a [projector](services/catalog.md#gguf-repositories) it can use. When only the run as text fits, it runs as text and the offers' fit and the swap check say `textOnly`. The fit counts 2.0 GiB more for pictures on vLLM and 0.75 GiB on llama.cpp, estimates that no run has measured. The [agent](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) accepts the new engine flags with their one value; with an older agent the model runs as text. A deployment stored before stays text. A safetensors model marked image-and-text with no `vision_config` no longer says `readsImages` in the lookup.

## 2026-12-31, a vLLM image with the bitsandbytes add-on

A new workflow, [`engine-image-vllm`](operations/ci.md#the-engine-image-vllm-workflow), publishes `ghcr.io/carmonaai/engine-vllm`: the official vLLM 0.35.0 image plus `vllm-bnb-plugin` 0.0.3 and `bitsandbytes` 0.51.0, pinned by sha256, two wheels of about 50 MB. The official image cannot load a pre-quantised bitsandbytes copy. No launch uses the new image yet, and such a copy is still `model_not_runnable`.
## 2026-12-31, a per-layer table is not counted on the card

The [fit](services/catalog.md#gguf-repositories) of a GGUF no longer counts a per-layer table that comes as the last part of a split file, which llama.cpp leaves off the card, so Qwen4-35B-A3B in a four-bit file now fits a 24 GB card by the rule, and a launch with no file named may pick a bigger file than before. The download and the disk still count the whole file. The check before a [change of model](api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check) to a GGUF repository now counts the whole file in `bytesToDownload`, since what the machine holds of that repository may be another file.
## 2026-12-31, the API takes pictures for a model that reads them

`POST /v1/chat/completions` takes [pictures](api/reference.md#pictures), PNG or JPEG sent as `data:` URLs, for a model whose entry says it reads them, and `GET /v1/models` marks such a model with `reads_images`. A picture is held to limits read from its own header, no address is fetched, and the API neither stores nor logs one; a [batch](api/reference-batch.md) takes text only. Where a request may bring pictures, inference-service [reads bodies of 16 MiB at least](services/inference-request-limits.md#the-size-limit), so a body over one model's window and under that is now 413 `context_length_exceeded`, not `request_too_large`. No model the platform launches says yet that it reads pictures.

## 2026-12-31, virtual machines can be rented from five providers

Besides Lium, the platform can now rent a [virtual machine](operations/vm-machines.md) with one card from [UpCloud](operations/providers/upcloud.md) in Helsinki (by the started hour), [Verda](operations/providers/verda.md) in Finland (counted in started steps of ten minutes), [Hyperstack](operations/providers/hyperstack.md) in `CANADA-1` (by the started minute), [DigitalOcean](operations/providers/digitalocean.md) in Toronto and [Runcrate](operations/providers/runcratevm.md) in three cities (both by the second, a minute at least). Each is off until its key file exists, and nothing of it is offered before `rental.vm.agent-image` is set, nor to an organization that `rental.organizations` does not list; the new [settings](operations/configuration.md#deployment-service) are `rental.vm.*` and `rental.providers.<id>.*`, and such a machine has 30 minutes to come up. An offer names a type of machine and a region, and is shown only when it has a price above 0 and a card that `catalog/gpus.json` names with 16 GB or more, and is inside the price cap and the floors of RAM and disk; one read of any provider's list is given up after 10 s. The rules of the money now hold for every provider: a create is not sent again without a guard against a repeat, a delete is sent again and the run billed until the machine is proven gone, a run is rounded up to its provider's billing step, a fault in one provider's [sweep](operations/rented-machines.md#the-sweep) stops that provider's pass alone, and a price of 0 or less that the read of a machine says counts as none. Each run records its provider, and the clients of the five share one class for their HTTP calls. What was not tried against a provider is on its page.

## 2026-12-30, the model list can keep one publisher's repositories

`GET /catalog/models` takes [`author`](services/catalog.md#models), the name of a user or an organization on Hugging Face, and lists that publisher's repositories only; the MCP tool [`models_search`](services/mcp.md) takes it too. `author=unsloth` lists what Unsloth publishes. The models are read from Hugging Face, like every list of the catalog, and the same rows are hidden.

## 2026-12-30, draft heads are no longer versions, and a model with no task is listed

The `dflash-`, `dspark-` and `lilicorr-` files of a GGUF repository are no longer [versions](services/catalog.md#gguf-repositories) of its model: the smallest one, whose header speaks for the repository, could be such a draft head and have the whole repository refused. A safetensors repository with bitsandbytes weights, or with `bits` and no `quant_method` (MLX), is now `model_not_runnable` at the [lookup](services/catalog.md#models) and the launch, and is in no list, smaller versions included, since the engine cannot load it. A repository the hub gives no task is now listed when it shows a chat template, in both formats, so the Hugging Face list is wider than before, for every publisher. `TQ1_0`, `TQ2_0` and `NVFP4` are read as the quantization word of a file.

## 2026-12-27, password checks take turns, and every request body has a cap

account-service now runs [at most four password checks at once](services/account.md#passwords); the others wait up to 2 s for a turn and then answer 429 `rate_limit_exceeded` (sign-in, sign-up, the confirm of a password reset, the e-mail change, a new personal token and the operator's provision). The [sign-in brake](services/auth.md#wrong-passwords-at-sign-in) and the [count for a new personal token](services/auth.md#personal-tokens) give such a try back. The gateway now takes [at most 1 MB of body](services/gateway.md#what-v1requestfilter-refuses) on every route outside `/v1/`, as it did on `/mcp`: more is 413 `request_too_large`.

## 2026-12-27, a dense Qwen opens as many slots as any other model

A launch that names no `slots` no longer holds a `qwen3_5` on one card to 16 for drafting: it [opens](services/catalog.md#what-a-launch-runs) as many as its room gives, up to 62, like every other model on vLLM. A `qwen3_5` that drafts was measured at 39 slots on a 24 GB card, and 16 was the slowest there. A deployment that exists keeps its stored slots until a resume with `settings` or a change of model calculates them again. [Decision](reference/decisions.md#engineering).

## 2026-12-26, a full disk has its own reason, and head numbers no model has no longer fail a launch

A launch or a resume whose engine image finds no room on the machine's disk now ends `failed` with [`machine_disk_full`](api/reference-usage.md#deployments), not `engine_failed` ([the image pull](operations/own-machine.md#the-image-pull)). A `qwen3_5` or `qwen3_5_moe` whose `config.json` gives a layer, head or kernel number above 4,096 no longer makes the [launch](services/catalog.md#what-a-launch-runs) answer 500: it drafts nothing.

## 2026-12-26, a reset that meets the erasure of its account answers like any other

A password reset or a verification resend that meets the erasure of its account now answers 202 like any other, where it answered 500; an [e-mail change](services/account.md#the-three-links) in that moment answers 429. [`carmona.account.mail.failed`](operations/metrics.md) also counts, as `reset`, a reset mail not sent because the address could not be read again, and the warning is written also when the link cannot be taken back.

## 2026-12-26, a rented machine keeps the KV cache in its RAM too

A launch on one card of a rented machine whose listing says its RAM now [keeps vLLM's KV cache in that RAM too](services/catalog.md#what-a-launch-runs): half of the RAM that goes with the card less 8 GiB, at most 40 GiB and none under 16, so a long prompt that comes again is not computed again once the card's cache has dropped it. Context, slots, model and precision are the same, and the customer is asked nothing. [`launch.kv-offload-gib`](operations/configuration.md#deployment-service) sets the most, 0 turns it off; a machine of your own never gets it. The [limits are recorded](reference/gaps-ceilings.md), row 152.

## 2026-12-26, a mixture-of-experts Qwen drafts on one card too

A launch of a `qwen3_5_moe` model whose repository ships a drafting head now [drafts with it](services/catalog.md#what-a-launch-runs) on a machine with one card, as a `qwen3_5` does: the same model, precision, context and slots, and in the one measured run more tokens a second. Its automatic slots are not held to 16, and drafting above 16 users was not measured ([row 145](reference/gaps-ceilings.md)).

## 2026-12-26, a large machine runs more requests at once

A launch that names no `slots` now [opens](services/catalog.md#what-a-launch-runs) one for every 16,384 tokens of nine tenths of the room, up to 62, where that is more than the one for every 4,096, up to 16, that it opened before; the context does not change. A `qwen3_5` on one card stays at 1 to 16 unless `launch.draft-tokens` is 0. A deployment that exists keeps its stored slots until a resume with `settings` or a change of model calculates them again. [Decision](reference/decisions.md#engineering).

## 2026-12-26, a whole answer nobody takes ends its connection

A caller that takes nothing of a non-streamed answer for the model's `idle-timeout`, while part of it waits to be written, is now [disconnected](requests/ending.md) too, and the bytes of its request body are given back. The request stays `ok` and billed in full. The answer is written in pieces of 16 KiB, so a caller that keeps reading a long one is not ended.

## 2026-12-26, a rented machine's download speed is kept however the download ends

The [speed said on an offer](services/catalog.md#machines) was kept only when a download finished or the machine was given back as too slow, so after a slow download that a customer cancelled the next one read the provider's own figure. It is now written while the download goes on, from 12 GiB arrived, and stays after a cancel, a stall or a failure.

## 2026-12-26, what an engine answers is read up to fixed bounds

An answer of an engine now comes in [a bounded number of pieces](requests/relay.md), taken from the limit it is read with, and one event of a stream holds at most 1 MiB, in at most 4,096 lines and pieces. An answer past a bound is an `engine_error`: a 502 before the first event, an `error` event after it. One read of a replica's `/metrics` page ends within `scrape-every`, and a page not read in full by then [counts as no answer](reference/glossary-customers-and-capacity.md). deployment-service reads at most 256 KiB of an answer of a machine's agent, and at most 2 MiB of the read of its engine, which carries the log ([your own machine](operations/own-machine.md)). It holds such a body in one array however small its pieces, and of a measured stream it keeps [at most 4,096 lines with data](services/deployment.md#a-launch).

## 2026-12-26, one request and one organization are held to three more bounds

One organization holds at most [64 of the 96 places of the inference route](services/gateway.md#the-route-table) on each gateway replica, each until its call ends, and past that the answer is 429 `gateway_busy`. In inference-service it holds at most half of the room for request bodies, and that half is never less than one request of the largest size; past it the answer is [503 `server_busy`](api/index.md#codes-inference-service-writes). A caller that takes nothing for the model's `idle-timeout` while part of its stream waits to be sent is [disconnected](requests/ending.md): the request ends `cancelled`, or `ok` where the service had read the engine's stream to its end, and is billed what was counted. The engine's idle time now runs only while its next event is asked for. The calls that need no token are [counted by client address](api/index.md#rate-limits) also when they carry one.

## 2026-12-26, wrong passwords are counted at sign-in, and a password reset closes more

Sign-in answers 429 `rate_limit_exceeded` with `Retry-After` after [10 wrong passwords](services/auth.md#wrong-passwords-at-sign-in) for one e-mail from one client address in 15 minutes. A [password reset request](api/reference-console.md#post-accountspassword-reset) answers 202 before the mail is sent, never 503, and no link is mailed to an address the account no longer has. A completed reset, and a change of address, end the account's other reset links. The account's sessions are ended again once a reset is committed, a sign-in that had begun when they were closed [opens none](services/auth.md#why-it-is-like-this), and signing out ends the session the cookie names, also with a secret already replaced.

## 2026-12-26, the alert on stored usage counts only reports answered 2xx

[`UsageIngestionStalled`](operations/alerts.md) takes as stored only a usage report answered 2xx and as served only a request answered 2xx, and it fires also when no report was ever stored. The revenue dashboard counts a report answered with anything else as rejected. A report that usage-service refuses on its own with 400 is dropped and logged, not sent again.

## 2026-12-26, by chat, a role above member needs scope spend

`member_set_role` now asks for a [personal token](services/mcp.md#errors) of scope `spend` for any role but `member`, so making somebody an owner or an admin by chat takes that scope.

## 2026-12-26, `ci` runs in ten jobs and every action is named by its commit

[`ci`](operations/ci.md#the-ci-workflow) builds and tests in seven jobs side by side, dealt by `docker/pick-modules.sh ci`, keeps the simulated engine's image between runs, and the batch file-expiry test moves `expires_at` back instead of waiting. Every action of another repository is named by its full commit, which `docker/check-copies.sh` holds. The pages now say that an image package which a public repository's workflow creates is public from its first push ([publishing](operations/ci.md#the-agent-image-workflow)).

## 2026-12-26, the usage routes and account creation ask for the internal token

The five usage routes that only our own services call, and `POST /accounts`, now need the [internal token](architecture/hardening.md#7-internal-endpoints-carry-a-shared-secret-override-7). inference-service and usage-service do not start without the file, so a stack of your own has to mount it for both. The calls the gateway makes stay open: it never holds the token.

## 2026-12-26, an installation may have no public model

`CARMONA_INFERENCE_MODELS` set and empty now removes the configured public models while the model registry is on. Without the registry the service does not start ([No public model](services/inference-configuration.md#no-public-model)).

## 2026-12-26, a model with its own drafting head answers faster on one card

A launch of a `qwen3_5` model whose repository ships a drafting head now [drafts with it](services/catalog.md#what-a-launch-runs) on a machine with one card, where the context still fits beside it: the same model, precision, context and slots, and in the measured runs more tokens a second. [`launch.draft-tokens`](operations/configuration.md#deployment-service), 2 as shipped, sets the tokens drafted at a time, and 0 turns it off. A change of model that drafts says 60 s more of `switchSeconds`. The ceiling is [row 145](reference/gaps-ceilings.md).

## 2026-12-26, the time with no answers of a change of model grows with the model

For `vllm` the [`switchSeconds`](api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check) of a change of model is now 200 s plus 5 s for each 10^9 bytes of the new model's weights, where it was 170 s for every model: a large one was refused for more than twice as long as said. `basalt` stays at 20 s and `llamacpp` at 60 s. `readyAt` and the minutes and `Retry-After` of [503 `model_switching`](services/inference.md#what-the-service-refuses) follow it, and `too_little_time` now asks for more time left on a rented machine for a large model ([row 125](reference/gaps-ceilings.md)).

## 2026-12-25, waiting batches start when a change of model ends

The hold on the batches of a model is now [released](services/batch.md#batches-wait-while-a-model-is-changed) when its change ends (`DELETE /internal/batch-holds`), so a waiting batch starts within seconds and not after 2 minutes, and the batch worker leaves a model that is being changed alone for 10 s at most. The `Retry-After` of [503 `model_switching`](services/inference.md#what-the-service-refuses) is now half of what is left, from 5 to 60 seconds, so a client is not sent away long past the end. `glm`, `glm4`, `glm4v_moe`, `seed_oss` and `jais2` models now [count as having a key bias](services/catalog.md#what-a-launch-runs) unless their config says otherwise.

## 2026-12-25, a model with a key bias runs with a full-precision cache

A vLLM model whose key projection has a bias, Qwen2.5 among them, now starts with `--kv-cache-dtype auto` instead of `fp8`, which published runs show to ruin its answers ([what a launch runs](services/catalog.md#what-a-launch-runs)). Its cache holds about half the tokens, so its automatic context and slots are smaller, and a model that barely fit may now be refused. A deployment made before keeps `fp8` until it is resumed with new settings or its model is changed. On one card the [fit rule](services/catalog.md#does-a-model-fit) now adds 7 % of the weights instead of 5 %. The ceilings are rows 140 to 143 of [the recorded ceilings](reference/gaps-ceilings.md).
## 2026-12-25, the platform measures how fast an engine answers

Once the engine of a launch, a resume or a change of model serves, the platform [asks it for one answer](services/deployment.md#a-launch) and a deployment's read carries [`answerSpeed`](api/reference-usage.md#deployments): the tokens a second one user gets and the wait for the first one. Nothing waits for the measure, and it is in no usage record or bill. The [reconciliation](operations/observability.md#the-reconciliation-against-the-engines-own-counters) no longer warns at a difference of 1,024 tokens or less, which covers these requests.

## 2026-12-25, a change of model reads the driver first

Before a change to the image in `engine.image` on a rented machine, the [check](api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check) now reads the cards and answers `rental_requirements` for a driver that does not start it, so nothing is stopped for an engine that cannot start. A driver that cannot be read refuses nothing ([row 128](reference/gaps-ceilings.md)). By chat, the words of that refusal name the driver too.

## 2026-12-25, tool calls and thinking for more model families

A vLLM engine now gets its tool-call parser from the words of the model's chat template: Qwen3.5 to 3.8, Qwen3-Coder (whose calls `hermes` could not read), Qwen3-Next, Qwen3-VL, GLM 4.5 to 5.3, Gemma 4, Nemotron 3, Granite 4, Hermes and SmolLM3 ([what a launch runs](services/catalog.md#what-a-launch-runs)). Qwen3.5 to 3.8, GLM 4.5 and 4.7 and Gemma 4 also get a reasoning parser, so thinking arrives in `reasoning`. Most of these have not run on a card ([row 135](reference/gaps-ceilings.md)). A machine's agent has to be updated to accept the new words. An older one refuses the flag by name and the engine starts without that flag alone: the reasoning parser and the cache-size switch no longer go together.
## 2026-12-25, a rented machine's download speed is read past the engine image pull

A rented machine pulls the engine image on the same link while the model downloads, so the average speed read far below the link, and a good machine could be [given back as too slow](operations/rented-machines.md#the-limits-of-a-run). That rule now starts at the eighth minute, not the third, and also needs the speed the agent reports to be below the floor. A finished download now records the [speed said on an offer](services/catalog.md#machines) only from 12 GiB. That floor limits finished downloads only: a machine given back as too slow still records the speed, at any size. Both times the figure is the average, or the agent's last speed where that is higher, at most twice the average.
## 2026-12-25, a deployment changes its model in place

A serving deployment [changes its model](services/deployment.md#the-change-of-model) on the machine it has, with the same model id and keys ([ADR 0015](decisions/0015-a-deployment-changes-its-model-in-place.md)). A [check](api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check) says first whether the new model fits, and [`POST` and `DELETE .../swap`](api/reference-usage.md#post-organizationsorgdeploymentsnameswap) start the change and cancel it. The old model answers while the new one is fetched, then finishes its open batches. During the switch the deployment is `switching_model` and new requests get 503 `model_switching`; every accepted answer is finished first. A new model that cannot serve brings the old one back. Nothing is billed from the stop of the old engine to the end of the change, and the settings asked by hand go to the new model where it allows them. A stop or a failure during a change also removes its download from a machine of your own. By chat the tools are `deployment_swap` and `deployment_swap_cancel` ([MCP](services/mcp.md)). The preview of a change names the context, slots and queue the new model runs with, and each of those asked for by hand that it cannot keep.

## 2026-12-25, the chat server says what to do next

By chat, `confirm_stale`, `scope_too_small` and `result_too_large` now say what to do next, `action_preview` offers only the tools of the token's scope, the instructions name micro-BRL, micro-USD and reais and say that no tool rents, a text that was cut ends in …, the two models of a change are marked as data, and `offers_list` keeps the cheapest by US dollars ([MCP](services/mcp.md)). `confirm_stale` no longer says that the confirmation of a launch or a resume stops after one use.

## 2026-12-25, the fit counts more for vLLM on one card

On one card the [fit rule](services/catalog.md#does-a-model-fit) now counts 1.40 GiB plus 5 % of the weights for the engine's own part, since a large model was called fitting and then did not start. For a model whose weights fill most of the card, the automatic context there can be about half of what it was and the automatic slots can fall too, contexts well below the old limit are refused, and a model that barely fit may now be refused. Several cards and GGUF files are counted as before. What the figure rests on is in [known ceilings](reference/gaps-ceilings.md).

## 2026-12-25, a launch on vLLM sizes its cache as before

The platform now sends `--no-enable-extensible-kv-cache` with every new vLLM engine, at a launch and at a resume with new settings, so that a model that fits its cards tightly still starts on v0.35.0. A deployment made on the older engine and resumed without new settings stays as it was. On a machine whose agent does not know the switch, the engine is started once more without it and without `--reasoning-parser`: update that agent. See [the speed settings](operations/own-machine.md#the-speed-settings).

## 2026-12-25, the vLLM engine image is v0.35.0

A rented GeForce card needs driver 595 or newer for vLLM models; the other engines keep 580. On vLLM a `max_tokens` that does not fit beside the prompt cuts the answer instead of refusing it, and `context_length_exceeded` then speaks of the prompt alone. The list of loadable architectures follows the engine ([own machines](operations/own-machine.md#the-driver-the-engine-needs)).

## 2026-12-25, the agent accepts vLLM's switch for the old cache sizing

The machine agent's table for vLLM has a new switch, `--no-enable-extensible-kv-cache`: with it, a newer vLLM sizes its conversation cache from an estimate, as older versions do, instead of from the memory free after warmup, which can leave less room on a card. The platform does not send it yet, and the agent never adds it, because vLLM 0.30.0 does not know it. It is in [the runbook](operations/own-machine.md#the-speed-settings).

## 2026-12-25, a second start of vLLM reuses what the first one compiled

The machine agent gives the container of a vLLM engine a second Docker volume at `/root/.cache/vllm`, named as the model cache with `-vllm` after it, so a restart, a resume on the same machine and the way back after a model change load what was compiled before. A vLLM engine that ended by itself with an error takes the volume along, because a file cut short there could stop every later start. Nothing removes old entries. It is in [the runbook](operations/own-machine.md#watch-the-cache-volume) and [ADR 0011](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md).
## 2026-12-25, a failed start on several cards gives the worker's cause

On two or more cards the error of the worker that failed is followed by errors of the engine's core that only say a worker failed, and the [event `engine_log`](services/deployment.md#events) could show one of those. Such a line now gives way to any other exception line of the log. The lines were read in the source of vLLM 0.30.0 and 0.35.0, not in the log of a start that failed on two cards.

## 2026-12-25, a power-limited machine is listed a little later

In the [order of the market's offers](services/catalog.md#machines), a machine whose cards Lium says run under a power limit now counts as if its price were 5 % higher, since such a card is slower. Among nearly equal prices the machine without the limit comes first. No offer is left out, no price shown changes and the answer of the offers has no new field.

## 2026-12-25, a failed engine start gives its cause in more log shapes

The [event `engine_log`](services/deployment.md#events) now takes the engine's exception also from a line with the engine logger's `ERROR` prefix, and from a bare `ValueError: ...` line that is not the wrapper's own. Two failed starts of vLLM 0.35.0, made outside the platform, had only these two shapes: by the old rule the event would have shown the last five lines, which end in `Engine core initialization failed`.

## 2026-12-25, ended processes no longer pile up on a rented machine

In the `agent-rental` image the agent was process 1 of its container and did not collect ended processes that lost their parent, so they stayed as zombies, more with every model change. The entry script now runs the agent under [`docker-init`](operations/own-machine.md#tls-mode-for-a-machine-reached-over-the-open-internet), which collects them, and [the publishing workflow](operations/ci.md#the-agent-rental-image-workflow) tests the built image before it pushes it. It takes effect with the next published rental image.

## 2026-12-25, the agent counts the CPU limit at the root of its container

The `machine.cores` of the machine agent's status is now lowered to the CPU quota in `cpu.max` at the root of its container's cgroup, rounded down and at least 1. A rented machine can hold its provider's limit only there, and the agent then said more CPUs than the machine gave it. See [the download routes](operations/own-machine.md#the-download-routes).

## 2026-12-25, a broken pull of an engine image is tried again

The machine agent tries a pull that breaks up to 5 times, with waits of 2, 4, 8 and 16 seconds, before it answers `image_pull_failed`; one reset connection no longer ends a launch. What a new try cannot help, an image the registry does not have or refuses, or a full disk, still fails at once. See [the image pull](operations/own-machine.md#the-image-pull).

## 2026-12-25, batches wait for a model change

batch-service has a new internal call, [`PUT /internal/batch-holds`](services/batch.md#batches-wait-while-a-model-is-changed): while it is repeated, the batches of a model made after a given time wait, and the answer counts the lines the older ones still have to run. A worker answered `503 model_switching` now takes other batches until the answer's `Retry-After`, without counting an attempt. batch-service mounts the internal secret from now on and does not start without it.

## 2026-12-25, a model being changed says so to new chats

While the model of a deployment is being changed, a new chat for it gets [503 `model_switching`](services/inference.md#what-the-service-refuses), which names the old model and the new one and carries a `Retry-After`; requests accepted before, also the queued ones, finish. It is not billed, it leaves a refusal record, and [`ErrorShareHigh`](operations/alerts.md#errorsharehigh) leaves it out. inference-service also answers [`GET /internal/in-flight`](services/inference.md#the-routes), the requests in flight of a registered model over all its replicas.
## 2026-12-25, the agent accepts speed settings and lists its flags

The machine agent now accepts `--max-num-batched-tokens`, `--kv-offloading-size` and `--speculative-config` (drafting with the model's own head only) for vLLM and `-t` for llama.cpp, each within a closed range, and its status lists the flags it accepts for each engine kind. With `--kv-offloading-size` the engine's shared memory grows by that much, and the machine needs 16 GiB of RAM beyond it. The platform sends none of the four yet. See [the speed settings](operations/own-machine.md#the-speed-settings) and [ADR 0011](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md).

## 2026-12-25, the agent says what the machine is and where a download's time went

The status of the machine agent now holds `machine`, the cores and the memory in bytes. Its [GPU read](operations/own-machine.md#the-gpu-read) gives each card's driver version, power limit, highest power limit, PCIe generation and PCIe width too, and a download answers `timing`: the milliseconds the files took and those spent on the network, writing, hashing and flushing to disk, with the protocol. The backend does not read these yet, and the customer's answers do not change. See [the download routes](operations/own-machine.md#the-download-routes).
## 2026-12-25, a check before another model goes onto a running machine

A new read, [`GET /organizations/{org}/deployments/{name}/swap-check`](api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check), says whether another model could take the place of the one a deployment serves on the machine it has, what it would run with and how long the change would take; it writes nothing, and nothing changes the model yet. It has its own gateway route.

## 2026-12-25, a registry entry can be marked as changing its model

A new internal call, [`PUT /models/{id}/switching`](services/model.md#the-five-calls), marks an active entry with the model it runs, the one it will run and when; the entry and the list of active models answer the mark. The next registration of that model id writes the entry again, with the same or other content, and takes the mark off.
## 2026-12-25, a second list of engine images for the agent

The machine agent reads an optional `AGENT_MORE_IMAGES`, engine images in the form of `AGENT_ALLOWED_IMAGES`. It starts them and names them in its status, but pulls one only when an engine or a download asks, and the pull at start still takes the one image of the first list. See [Run on an own machine](operations/own-machine.md).

## 2026-12-25, the agent's download can bring the engine image

A `PUT /v1/download/{id}` of the machine agent may name an `image` of its allow list. The download is then `DONE` only when that image is on the machine too, when it has to be pulled 40 GiB of room are asked for it before the first byte, and a failed pull ends it as `image_pull_failed`. See [the download routes](operations/own-machine.md#the-download-routes).

## 2026-12-25, the agent downloads beside a running engine

The machine agent accepts a model download while an engine runs, so the files of the next model can come down while the old one answers. It never removes the model the engine serves to make room, and its status answers version `"3"` with the free disk and the models in the cache. See [the download routes](operations/own-machine.md#the-download-routes).

## 2026-12-25, the fit of new settings before a pause

A new read, [`GET /organizations/{org}/deployments/{name}/fit`](api/reference-usage.md#get-organizationsorgdeploymentsnamefit), says whether the deployment's model fits its machine with another context, number of slots or queue, before a pause; it writes nothing and says nothing about price or whether a rented machine can be had again.

## 2026-12-25, a null field in a chat call counts as not sent

A chat call whose `max_completion_tokens` is `null` now keeps the `max_tokens` it names, so a `max_tokens` out of range beside it is a 400, and `"n": null` counts as not sent instead of being refused. See the [request fields](api/reference.md#request-fields).

## 2026-12-25, new settings at the resume of a deployment

A stopped or failed deployment can be [resumed with a new context, number of slots or queue](api/reference-usage.md#post-organizationsorgdeploymentsnamecancel-stop-resume-and-end), under the same name and model id, over the API and, for a machine of your own, in chat. A number left out is chosen by the service, and the deployment's spec says which numbers the customer sent.

## 2026-12-24, an answer may be as long as the context

A launched deployment now registers its context window as `max-output`, so `max_tokens` may name up to the window; one that was already running keeps its cap until its next start. A request that names none still gets 8,192 at most, except near the end of the window, where no number is sent and the engine gives what is left. A request's weight in the token budget counts at most 8,192 for the answer. On an organization's own deployment a named number that cannot fit beside the prompt is shortened; when the estimated room is under its margin no number is sent, and the engine gives what is left of the window or refuses a prompt over it as `context_length_exceeded`. A named number of at most 256 (an eighth of a window under 2,048) is always sent as named ([the allowlist](services/inference.md#the-allowlist)).

## 2026-12-24, a launch needs no numbers

The context and the slots that a launch does not ask for are [calculated from the room on the machine](services/catalog.md#what-a-launch-runs): the context three quarters of it, one vLLM slot for every 4,096 tokens of nine tenths of it, up to 16, and llama.cpp settings grown into the room its file leaves. `context` of the catalog offers is optional, the MCP server's `offers_list` sends none, and a llama.cpp deployment has no token budget.

## 2026-12-24, the sweep counts only what it deleted

The sweep of the provider account counts `pod_deleted` and `template_deleted` only for a delete the provider accepted, so [`RentalStrayDeleted`](operations/alerts.md#rentalstraydeleted) no longer fires for a pod the provider had removed by itself.

## 2026-12-24, a model the service cannot know yet is a 503

Before inference-service has read the list of registered models once, a model it does not know is a 503 `server_busy` with `Retry-After`, not a 404 `model_not_found` ([registered models](services/inference-registered-models.md#start-and-a-model-service-that-is-not-there)). The `UsageIngestionStalled` alert no longer counts 503 answers.

## 2026-12-24, a request never weighs more than its context window

A request's weight in a replica's token budget was its input estimate plus `max_tokens`, which can be more than one sequence holds. It is now at most the context window: a budget of two windows runs two requests that name no `max_tokens` on a model whose cap is its window, where the second was a 429 `model_busy` ([admission](requests/admission.md)).

## 2026-12-24, the alerts hear a failed launch, a meter that falls behind and a sweep that cannot work

Prometheus now has [alert rules](operations/alerts.md) for a launch that fails, an engine that no deployment owns, a meter that fails or falls behind, a rented machine that no row owned and a sweep of the provider account that cannot do its work. Nothing pages anybody yet.

## 2026-12-24, an error inside a stream fails it

An error an engine reports inside a stream after part of the answer now ends the stream with `engine_error`: the request is recorded as failed and not billed, where it was relayed and billed as a success. See [the relay](requests/relay.md).

## 2026-12-24, a dead engine is not billed while the watch decides

The [line of a run](data/money.md#a-machine-hour-is-a-second-chain) now ends at the first missed health read, where the time was billed until the watch gave up.

## 2026-12-24, a request without a tier, and a control string in a schema

A request without a tier is a 401 `invalid_api_key` and a usage event without one a 400, where both failed with a 500. A llama.cpp model's refusal of a prompt over its context is `context_length_exceeded`. A chat-template control string in a `response_format` schema is a 400 `control_token_in_content`, whose text names `response_format`.

## 2026-12-24, an offer names the edition of its card

An offer of an RTX PRO 6000 [says its edition](services/catalog.md#machines) when the listing names it, and a B300 now counts 268 GB a card instead of 288.

## 2026-12-24, JSON output on vLLM models

A model served by vLLM now takes `response_format` `json_object` and `json_schema`; other engines keep refusing it, and a refusal vLLM gives only inside a stream is a 400 that is not billed. See the [request fields](api/reference.md) and the [inference service](services/inference.md).

## 2026-12-24, the catalog knows eight more cards

The table of GPUs has eight more cards, so fewer offers of the providers are left out, and the [estimated latency](services/catalog.md#latency) of an offer rounds up to the next 50 ms.

## 2026-12-24, a template the provider refuses fails the launch at once

A rented launch whose template the provider refuses now [fails at once](operations/rented-machines.md#what-a-rental-does), with its reason and at no cost.

## 2026-12-24, on a machine of your own the agent stands in front of the engine

The engine is published on loopback and the agent serves [its port](operations/own-machine.md#the-engines-port) with four routes, so the engine's control routes are closed to the network. The agent now runs with `--network host`, and an outage of the agent counts as misses of a serving deployment.

## 2026-12-24, two old advisories checked, and billing names its cause

The two advisories of [row 17](reference/gaps.md#4-closed-rows) were checked and neither applies. The warnings of billing's jobs name the class of the root cause, and the MCP server's `offers_list` and `presets_list` say what can be rented by chat.

## 2026-12-24, the startable preset shows our own speed

The startable preset shows [the speed we measured](services/catalog.md#our-measurement). A launch that leaves the slots out and asks a long queue opens fewer slots instead of a 400.

## 2026-12-24, a slot that cannot be given back

When the lease store fails while a request runs, the slot that cannot be given back no longer changes the customer's answer.

## 2026-12-24, an automatic choice opens up to 8 chats at once

Where the platform [works out the slots](services/catalog.md#what-a-launch-runs) itself it now opens up to 8, where it stopped at 4.

## 2026-12-24, smaller repairs of the stack and of CI

The overlay that runs MinIO no longer fails on a second start. CI fetches the modules by a clone first, with no call to GitHub's API, and only one job saves the Maven cache, which the check of a branch starts from ([CI](operations/ci.md)).

## 2026-12-24, a dearer rented machine is given back

A rented machine that costs more than the price it was rented at is given back and the deployment fails `price_changed`; on a cheaper one the run takes [the lower price](operations/rented-machines.md#the-platforms-own-total).

## 2026-12-24, a stream that says nothing is an engine error

A streamed request whose engine answers 200 and sends no event was billed as a success; it is now a 502 `engine_error` that nobody is billed for ([the relay](requests/relay.md)).

## 2026-12-24, more time can be bought for a rented machine

With the shipped settings a serving rented run now takes [more time](operations/rented-machines.md#more-time).

## 2026-12-24, Docker's data lies on the rented machine's volume

A rented machine keeps Docker's data on its volume, and only a machine whose [disk holds the model](operations/rented-machines.md#the-disk-a-model-has-to-fit-in) is rented for it.

## 2026-12-24, a prompt that is too long is refused in our own words

An engine's refusal of a prompt over its context is a 400 [`context_length_exceeded`](api/index.md) in Carmona's words, and a request the engine refused with a 4xx counts no input tokens and is not billed.

## 2026-12-24, inference-service reads rented machines

The reconciliation, the engine contract check and the health reads of replicas now trust a rented machine by its certificate pin, as the requests do, and a replica that cannot be scraped writes one warning a minute.

## 2026-12-24, one row for each machine in offers_list

The [MCP tool](services/mcp.md) `offers_list` has one row for each machine, with `gpuCounts` when a model fits more than one number of its cards.

## 2026-12-24, the offers say how fast a machine really downloaded

The platform now keeps the download speed it measured on a rented machine. The [offer of that machine](services/catalog.md#machines) carries it as `measuredDownloadMbps`, a machine [given back as too slow](operations/rented-machines.md#the-limits-of-a-run) is listed last among those of its price for a week, and the failed deployment says the speed.

## 2026-12-24, a launch can say the most it pays per hour

A launch and a resume of a rented machine take an optional [`maxPricePerHourMicroUsd`](api/reference-usage.md#post-organizationsorgdeploymentslaunch). A machine that costs more an hour by then is refused with 409 `price_changed` and its price, before anything is written. The ceiling also holds at the rent and on the running machine, where a price above it fails the run `price_changed`. Row 80 of [Known gaps](reference/gaps.md#4-closed-rows) is closed.

## 2026-12-23, a branch is tested with the whole stack when that matters

[The check of a branch](operations/ci.md#the-check-workflow) now also starts the stack and runs the smoke test when a change touches `docker/`, a `pom.xml`, a `src/main/resources` file or a library. A change of the `docker/check-*.sh` scripts alone no longer tests every module, a run with new Maven dependencies starts from the cache of `main`, and the two tests of deployment-service that need Docker now run with the integration tests.
## 2026-12-24, a connection that asks for nothing is closed

The gateway limited how long a request body may take to arrive, and not how long a connection may stay open without a request. It now [closes such a connection after 75 s](services/gateway.md#what-v1requestfilter-refuses): before the first request, while a request head is still arriving, and between two. A running request is never cut by it. What it does not bound is row 100 of [Known gaps](reference/gaps-ceilings.md).

## 2026-12-23, a refused engine start says why

When Docker refuses to pull, create or start an engine, the [agent's answer](operations/own-machine.md#the-agents-routes) now holds what Docker said, with the secrets replaced, so the [event `engine_log`](services/deployment.md#events) shows the cause where there was nothing. The agent keeps the end of a long message and no longer its first 200 bytes, and deployment-service writes one warning line for an engine that stopped before it served. An agent image built before this answers an empty `log`, as before.

## 2026-12-23, a rent that was never asked costs nothing

A rented run for which [no rent call was ever sent](operations/rented-machines.md#releasing-a-machine), as when the provider refuses the template, is now closed at no cost at once, instead of being counted until a pod could no longer appear. A machine given back as [too slow](operations/rented-machines.md#the-limits-of-a-run) leaves its measured speed in the log, and [Lium's price list](services/catalog.md#freshness-and-limits) is now kept 5 minutes instead of 30.
## 2026-12-23, the engine can use the GPU of a rented machine

Inside a rented machine no container with a GPU started, because the kernel refused the device rules of the NVIDIA toolkit there. The `agent-rental` image now [sets `no-cgroups = true`](operations/own-machine.md#tls-mode-for-a-machine-reached-over-the-open-internet) for the toolkit, and [its build](operations/ci.md#the-agent-rental-image-workflow) fails without that line. An image published before this has to be published again, and `rental.agent-image` set to the new digest.
## 2026-12-23, a request could be left without an answer

On a connection kept open for several requests, a request to the API could now and then get no answer at all, and wait until the caller gave up. The fault was in the HTTP server library of gateway-service and inference-service, which now run its fixed version. This closes row 98 of [Known gaps](reference/gaps.md).

## 2026-12-23, the money of a rented deployment is its whole cost and a true ceiling

In a deployment's [`rental`](api/reference-usage.md#deployments), `costSoFarMicroUsd` now adds all its runs, and `maxCostMicroUsd`, there and [in the catalog](services/catalog.md#machines), holds the [grace after the time limit](operations/rented-machines.md#the-platforms-own-total), so a run that ends at its limit no longer costs more than the maximum shown.

## 2026-12-23, a rented offer lists only the smaller versions its launch would take

For a [rented](operations/rented-machines.md) offer, [the smaller versions](services/catalog.md#smaller-versions) now leave out what a launch on it would refuse: a gated version, a GGUF version on more than one GPU and a version that the disk does not hold.

## 2026-12-23, an organization's own model answers at zero credit

At zero credit, [chat and the model list](services/gateway.md#the-credit-gate-and-the-brake-that-does-not-gate) are no longer refused at the gateway: a model the organization registered for itself, on a rented or an own machine, is never charged per token and is served, and inference-service answers the 402 for a public model. Files, batches and every other `/v1` path answer 402 as before. Roll out inference-service first and the gateway after it: the other way round, a public model is served without credit for that moment. This closes row 44 of [Known gaps](reference/gaps.md).

## 2026-12-23, a rented machine with no request, or taken away, ends its deployment

A serving rented deployment whose engine has counted no new token and has had no request running for `rental.idle` (60 minutes by default) is now [stopped](operations/rented-machines.md#the-limits-of-a-run) with the reason `idle_timeout`, and `idleSince` of its `rental` says since when no request came. A pod that the provider takes away while the deployment serves, or while it is checked, now [fails the deployment at once](operations/rented-machines.md#the-agent-of-a-rented-machine) as `machine_taken`, and nothing is rented again by itself. [More time](operations/rented-machines.md#more-time) is now refused for an organization that is not active, and a stop pressed while it is asked wins.

## 2026-12-23, more time for a rented machine

An owner or an admin can [add 1 to 4 hours](operations/rented-machines.md#more-time) to a serving rented deployment: `POST /organizations/{org}/deployments/{name}/extend`, which the gateway routes with the other actions. A repeat of the same body adds nothing, the money is counted before the provider is asked, and a provider that does not confirm the new end answers 503 `provider_unavailable`. By default a limit cannot go past the outer end asked of the provider at the rent. The read of the list behind an offer, and each call of an extend, now have 6 s instead of 20.

## 2026-12-23, rented machines: the time limit, a slow download, resume and the money of a deployment

A run of a rented machine now [ends at its time limit](operations/rented-machines.md#the-limits-of-a-run) (`time_limit`), and a machine that downloads the model too slowly is given back (`machine_too_slow`); either way the machine is deleted and nothing is rented again by itself. A resume of a rented machine reads today's price of the whole offer and is refused after a slow machine, for an organization that may no longer rent and over the budget. Every [deployment](api/reference-usage.md#deployments) on a rented machine answers `rental`, its money in US dollars.

## 2026-12-23, rented machines can be offered, rented, reached and given back

The code can now offer a machine of the rental provider, rent it for a launch, reach its agent over TLS pinned to the certificate that agent proved, and delete it. It is off by default, since nobody may rent, and **it has never run against the real provider**. A list of the provider that cannot be read no longer ends a start as `offer_gone`, a failed read of it is kept for 30 seconds for the offers, and the smaller versions of a model take a rented offer from an organization that may rent. What a rental does not do yet is in [Not built](reference/not-built.md). Pages: [rented machines](operations/rented-machines.md), [catalog](services/catalog.md#smaller-versions), [deployment](services/deployment.md), [money](data/money.md), [resilience](architecture/resilience.md) and [recorded ceilings](reference/gaps-ceilings.md).

## 2026-12-23, a model that was just registered answers its first chat

inference-service reads the list of registered models every 5 s, so a chat sent right after a model was registered could get 404 `model_not_found`. A chat request for a model name it does not know now waits for the end of the first read that starts after it, 2.5 s at most, and looks the name up once more. That read is brought forward to no sooner than 1 s after the one before, so at most one a second for all names together, and none while the reads are failing. At most 8 requests wait at a time in one instance; the next gets its 404 at once. Page: [Registered models](services/inference-registered-models.md#a-name-that-is-not-in-the-list).

## 2026-12-23, rented machines: the cost record, the settings and the gates of a launch

The ground for renting GPU machines from a provider is laid, and the service rents the pod of a run, but does not reach its agent, so **a rented machine cannot serve a model yet**. Each run that rents is written to `deployments.rental_run` before the provider is called, and its cost counts against `carmona.deployment.rental.budget-micro-usd`, which is 0 by default; a run whose machine is not yet deleted goes on counting. Nobody may rent by default. A launch on a rented offer now passes its gates before any row exists: who may rent, no Hugging Face token and no gated model, what the machine can hold, and the budget, with the new refusals `rental_token_refused`, `rental_requirements` and `rental_budget_short`. A rented machine is [released](operations/rented-machines.md#releasing-a-machine) by deleting it, and the hold on it is freed only when the provider confirms it gone, while a [sweep](operations/rented-machines.md#the-sweep) every minute deletes the pods and templates of the provider account that carry the platform's names and that no deployment owns. Six new reasons of a deployment are reserved for what will end a rented run. Pages: [rented machines](operations/rented-machines.md), [configuration](operations/configuration.md#deployment-service), [the API](api/reference-usage.md#errors-of-the-deployment-calls), [deployment](services/deployment.md) and [recorded ceilings](reference/gaps-ceilings.md).

## 2026-12-22, the image for a rented machine has an ssh server

The provider of a rented machine calls it running only after an SSH check, so the `agent-rental` image now has an ssh server: `root` by public key only, no password and no forwarding, host keys made at each container's start, and no `AGENT_KEY` in its environment. Carmona never logs in. Nothing is published by this change. See [TLS mode](operations/own-machine.md#tls-mode-for-a-machine-reached-over-the-open-internet) and [known gaps](reference/gaps-ceilings.md).

## 2026-12-22, mcp-service: the read, manage and spend tools

`mcp-service` now has forty tools. Nineteen need a token of scope `read`, seventeen more than before, for personal tokens, members, API keys, credit, usage, deployments with their events, figures and requests, the model catalog, GPU offers and presets; long answers are cut down before they reach the AI client. Fifteen need scope `manage`, for the account, organizations, members, API keys and personal tokens. Six need scope `spend`: they launch and resume a deployment on the organization's own machines, with a price ceiling per hour, stop, cancel and end a deployment, and test its chat. The sixteen tools that add access, remove something or need `spend` act only with a confirmation sentence from `action_preview`. A confirmation acts once, except that a launch, and a resume of a deployment that has not moved, reach the API again with it. A tool call starts a write only in its first 25 seconds, apart from revoking the test key of `chat_test`. A new page, [Connect an AI client](api/mcp.md), shows how to make a personal token and add Carmona's MCP server to Claude Code, and `docker/smoke.sh` has a section that drives `/mcp` through the gateway. Page: [MCP](services/mcp.md).

## 2026-12-22, mcp-service: the tools of an AI client

`/mcp` now has a service behind it. `mcp-service`, a new module with no database and no secret, speaks the Model Context Protocol in both its eras from one handler, with no protocol library in production, and offers the first two tools, `account_get` and `orgs_list`, both reads. Every tool calls the gateway again with the JWT it was given. It is in the compose stack, Prometheus scrapes it, and `check-mcp.sh` keeps its tools and the gateway's route metadata in step. Page: [MCP](services/mcp.md).
## 2026-12-22, a start waits for a moving engine image and shows it

`starting_engine` no longer ends 10 minutes after it began while the engine image is still coming in: the 10 minutes count again from the last time the pull was seen moving, at most 40 minutes in all (the new setting `carmona.deployment.pipeline.timeouts.starting-engine-max`). The deployment's answer fills `download` with the image's bytes in that state too, and `stateLimitSeconds` grows with it. A pull that stands still shows its bytes with no speed and its time runs on. A machine needs an agent that says `pull`; with an older one a start behaves as before. Pages: [Deployment](services/deployment.md#a-launch), [the API](api/reference-usage.md#deployments), [configuration](operations/configuration.md) and [run the stack on an own machine](operations/own-machine.md#the-image-pull).

## 2026-12-22, personal tokens

A signed-in person creates personal tokens with their password, lists them and revokes them: `POST` and `GET /auth/personal-tokens` and `DELETE /auth/personal-tokens/{id}`. A token is shown once and stored as its SHA-256, has a scope (`read`, `manage` or `spend`) and ends on its date, at most 365 days on. The gateway trades its hash for a JWT of 2 minutes. Logging out everywhere, a password reset and erasure delete the tokens, and the account export lists them. Pages: [auth](services/auth.md#personal-tokens), [account](services/account.md#export), [the API](api/reference-console.md#personal-tokens), [schemas](data/schemas.md), [topology](architecture/topology.md), [decisions](reference/decisions.md) and [the ceilings](reference/gaps-ceilings.md).
## 2026-12-22, the gateway has a door for personal tokens

`/mcp` takes a personal token (`cmn_pat_…`) and nothing else, exchanges its hash at auth-service for a JWT of 2 minutes on every call, with no cache, and passes the call to mcp-service with that JWT and without the token. Each route now says which scope (`read`, `manage` or `spend`) each method takes from such a JWT, and a route that says nothing answers 403 `not_for_personal_tokens`. `/mcp` refuses a foreign `Origin` and a body over 1 MB, each token has its own flood bucket (30 at once, 5 per second after that), and the access line names the token (`personal_token_id`). See [Personal tokens and `/mcp`](services/gateway.md#personal-tokens-and-mcp).
## 2026-12-22, the gateway does not proxy WebSocket upgrades

The gateway does not proxy WebSocket upgrades: they are handled as plain HTTP requests. No service behind it speaks WebSocket. Page: [Gateway](services/gateway.md).

## 2026-12-22, the capacity refusal no longer names a tier

The message of the 429 `model_busy` now reads "The model is at capacity; retry shortly." for every caller. One refusal answers a full model and a used-up tier share alike, and a model an organization registered for itself may have no tier limits at all, so "for this tier" was often wrong. The status, the code, the retry headers and the refusal of a `service_tier: flex` request are unchanged. Page: [the API](api/index.md).
## 2026-12-22, a machine with several GPUs is judged by the cards its engine uses

The fit counted the memory of every card for every engine, and the engine's own part once whatever the count, so a model could be called fitting and then fail to load. vLLM now counts all the cards of a machine and its 1.40 GiB on each of them, and llama.cpp and basalt count one card. A number of cards vLLM cannot split the model over (one that does not divide its attention heads, or above 8) is `does_not_fit` with `gpu_count_not_splittable`, and a launch answers 422 with the same word. Pages: [the fit rule](services/catalog.md#does-a-model-fit), [the API reference](api/reference-usage.md) and [recorded ceilings](reference/gaps-ceilings.md).

## 2026-12-22, each offer of the catalog says how far the machine is

A machine far from the platform's server starts every answer later, and nothing showed it before a choice. Each offer of the catalog now has `latencyMs`, the round trip from that server to the machine, with `latencyMeasured` saying whether it was measured (an own machine that answers) or estimated from where the machine is by a static table of round trips, rounded to 50 ms and wrong by about 25 %. It also has `downloadMbps`, the download speed a source states, as the source states it. Pages: [the catalog](services/catalog.md#latency) and [the product decisions](reference/decisions-product-and-billing.md).

## 2026-12-22, the backend looks at its machines by itself

A far machine could show as unavailable although it worked: each read of the offers asked every machine live and gave it one second for a whole new connection. deployment-service now looks at every machine by itself, at the start and every 10 seconds, with 5 seconds for each look, and the offers and presets answer from that memory without asking any machine. A machine is unavailable once it has given no good answer for 60 seconds, so one that goes off can still show as available for that long, and after a restart each shows as unavailable until its first look answers. The connect limit to an agent is now 3 seconds. Pages: [deployment](services/deployment.md#is-a-machine-there), [an own machine](operations/own-machine.md), [the catalog](services/catalog.md), [the API](api/reference-usage.md), [resilience](architecture/resilience.md), [hardening](architecture/hardening.md) and [the product decisions](reference/decisions-product-and-billing.md).
## 2026-12-22, the agent says how far an image pull is, and a rented machine pulls at start

`GET /v1/engine/{id}` of the machine agent has a new last member, `pull`: the downloaded and total bytes of the engine image, the speed and the seconds since a layer of the image last changed, or null. With `AGENT_PULL_AT_START=1`, which the entry script of the `agent-rental` image sets, the agent pulls its one engine image as soon as it starts, beside the model download, and an engine start waits for that pull instead of making its own. A machine of one's own gets the figures with a new agent image. See [the image pull](operations/own-machine.md#the-image-pull).

## 2026-12-17, an organization's own deployment runs without its tier's limits

A model an organization registered for itself (an id that starts with `org-`) no longer has the limits of the caller's tier unless its registration names limits for that tier: no per-minute bucket and no `x-ratelimit-*` header, no cap on the organization's requests in flight, and the whole fleet, slots plus queue places, for live calls. Its batch and flex lines keep half of the slots. A model of the configuration keeps every limit, and so does everything that protects the machine, including the gateway's flood brake. Pages: [admission](requests/admission.md#an-own-deployment-has-no-tier-limits), [capacity](inference/capacity.md), [the configuration of the inference service](services/inference-configuration.md), [tenancy](data/tenancy.md) and [the API](api/index.md). The page on [resilience](architecture/resilience.md) now agrees with [how a request ends](requests/ending.md) about what a cancelled stream is billed.

## 2026-12-17, the check of a starting engine survives an engine that closes its connection

An engine that closes its socket after every answer without saying so (HTTP/1.0) made the completion request of the launch check fail on a healthy engine, because the JDK repeats a GET that meets a closed socket and never a POST. The completion now goes out on a client of its own, built like the shared one with the same certificate pin and closed afterwards; the other reads still share one. A missed check is now one log line with the deployment, the run, the code and the try. See [Resilience](architecture/resilience.md).

## 2026-12-17, a cancelled answer of llama.cpp or basalt is counted by what was written

An engine that sends its usage only in the last chunk (llama.cpp, basalt) used to leave a stream the client left, or that ended in error or timed out, with 0 output tokens, though hundreds had been written. The usage event now counts one output token for each chunk relayed that carried content or reasoning, and the thinking part from the reasoning ones; a request with usage from the engine is unchanged. For a shared model with a price, a cancelled answer on such an engine is now billed its written output, as it already was on vLLM, and the count is a floor (a chunk may hold more than one token). Pages: [how a request ends](requests/ending.md), [the billing decisions](reference/decisions-product-and-billing.md) and [known gaps](reference/gaps-ceilings.md), whose llama.cpp metrics fixture is now a capture of a running server.

## 2026-12-17, the backend pins the certificate of an engine and never falls back to http

A replica of a model has an optional `pin`, the sha256 of its engine's certificate, kept by the registry for an `https` url only. The deployment service's engine probe and the inference service's engine client speak TLS 1.3, trust a pinned address by that one certificate (no chain, no name, no system list) and refuse an unpinned self-signed one; the deployment service's identity call proves a certificate with the agent key before its pin is believed, and both registration builders send the `https` address and the pin of a rented machine's engine. [The model service](services/model.md), [known gaps](reference/gaps-ceilings.md) and [the security page](architecture/security.md) say what is and is not closed.

## 2026-12-17, the agent can end TLS itself and prove who it is

With `AGENT_TLS=1` the machine agent serves its API and a narrow door to the engine over TLS 1.3 with one certificate made in memory at start, and answers `GET /v1/identity` with an HMAC proof under the agent key, so that a client can pin the certificate; `AGENT_KEY` carries the key when there is no file. The engine's create body now switches off the image's own health check for every engine. The `agent-rental` image and its manual workflow are in the repository and nothing is published. Pages: [TLS mode](operations/own-machine.md#tls-mode-for-a-machine-reached-over-the-open-internet), [the workflow](operations/ci.md#the-agent-rental-image-workflow), [configuration](operations/configuration.md), [ADR 0011](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md), [known gaps](reference/gaps-ceilings.md).

## 2026-12-17, a GGUF is sized with llama.cpp's own overhead and the image is pinned

The fit rule adds 0.50 GiB for the engine itself to a GGUF model and keeps 1.40 GiB for every other model, so the offers, the launch check and the choice of the file and the pool all follow one function and more GGUF files fit a small card than before. `carmona.deployment.engine.images.llamacpp` is now set in the shipped configuration to the pinned llama.cpp server image; the machine's agent must allow the same image, and an empty value turns GGUF off (it no longer stops the service from starting). See [Catalog](services/catalog.md#gguf-repositories), [Configuration](operations/configuration.md) and [Run on an own machine](operations/own-machine.md).

## 2026-12-17, the deployment service starts llama.cpp

A rental whose stored spec names the engine `llamacpp` is started after its download, which fetches every shard of the chosen GGUF file, with the arguments of the agent's llamacpp table: the file name (never a path), the alias, one window per slot and a pool of slots x context, the KV word `f16` or `q8_0`, and the key in `LLAMA_API_KEY`. A spec the recipe refuses (another KV word, no file, a pool above 8,388,608 tokens) ends the step with `engine_failed` and the detail `engine_args`, and the agent is not asked. The setting `carmona.deployment.engine.images.llamacpp` has no value in the shipped configuration. A vLLM or basalt rental builds what it did. See [Run on an own machine](operations/own-machine.md) and [Configuration](operations/configuration.md).

## 2026-12-17, a GGUF repository can be looked up, listed, fitted and launched

A repository of GGUF files is a model of its own format: its files are versions with a size and a quantization word, its attention numbers come from the header of the smallest file, and a launch starts llama.cpp with the file asked for or the biggest that fits the pool of slots x context. `GET /catalog/models` takes `format`, and the offers take `file` and `slots`. Nothing is served until a llama.cpp image is configured. See [Catalog](services/catalog.md#gguf-repositories), [Deployment](services/deployment.md#a-launch) and [known gaps and ceilings](reference/gaps-ceilings.md).

## 2026-12-16, llama.cpp is an engine word of its own

The engine word `llamacpp` is accepted wherever the word is checked (the model registry, the inference configuration and the name table), the launch check asks a llama.cpp engine for its own four metric families and the window at `meta.n_ctx`, and its KV size is the slots times the context of one slot, as it has no KV gauge. Its token budget is that registered number and its `/metrics` is read for nothing but the gauges and the prefix cache. Nothing changes for vLLM or basalt. Restart the model and inference services before the deployment service registers a llama.cpp model: an older registry answers 400 and the row fails with `registry_refused`. See [model service](services/model.md), [inference configuration](operations/configuration-inference.md), [observability](operations/observability.md) and [known gaps and ceilings](reference/gaps-ceilings.md).

## 2026-12-17, the machine agent knows the llamacpp kind

The agent's kind table has a third row, `llamacpp`: an entry `llamacpp=reference` starts llama-server from the GGUF file the download made, with `-m` built by the agent from the repository, the revision and a file name, and with the flags that keep the model on the GPU (`-ngl all`, `--fit off`) and the probe alive (`--metrics`) required. The engine key now has a name per kind, `LLAMA_API_KEY` for llamacpp, and the agent's log and returned tail hide whichever one the container holds. See [Architecture decision 0011](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) and [Run on an own machine](operations/own-machine.md).

## 2026-12-16, one metric name table per engine, read as plain text

The metric names of an engine are one table per engine word in inference-service, and the launch check of deployment-service holds its own list per engine. Every read of an engine's `/metrics` asks for `text/plain`, because basalt answers JSON to a request with no `Accept`. A basalt engine is scraped for its running, waiting and prefix cache figures and is checked on `context_length` and its own six families; its token counters are not compared with usage until they are measured, and a figure it does not report is absent, never 0. See [observability](operations/observability.md), [inference configuration](operations/configuration-inference.md) and [known gaps and ceilings](reference/gaps-ceilings.md).

## 2026-12-16, a registered model carries the engine word, and the request fields follow it

A registered model, its entry in the registry and a deployment's spec now carry an engine word, `vllm` or `basalt`, set by the platform and never by a customer; absent means `vllm`, and any other word is refused at registration and keeps a configured model from starting. `priority`, `cache_salt` and `continuous_usage_stats` go to a vLLM engine only; a basalt engine gets `stream_options` of `{"include_usage": true}` and nothing else of the three, while the thinking switch is sent to every engine. The engine's `timings` object is taken out of an answer like vLLM's `metrics`. See [model-service](services/model.md), [deployment-service](services/deployment.md), [inference-service](services/inference.md) and [tenancy](data/tenancy.md).

## 2026-12-16, presets, and a launch by preset

`GET /organizations/{org}/catalog/presets` answers the three presets of one checked-in file of the service: one that can start on a machine with its card (the others are shown as soon), each with the numbers its source measured and a code word for how. A launch with `preset` no longer needs a repository: it starts the pack of the preset on the basalt engine through the download step, or is refused with the new words `preset_unknown` and `preset_not_startable`. See [Catalog](services/catalog.md#presets), [Deployment](services/deployment.md#a-launch), [API reference](api/reference-usage.md) and [Known gaps](reference/gaps-ceilings.md).

## 2026-12-16, the platform starts the basalt engine

The machine agent now knows engine kinds: an entry of `AGENT_ALLOWED_IMAGES` is `kind=reference`, the kind comes from the image and never from a request, and a bare entry is vLLM. The deployment service builds the basalt request for a rental whose stored spec names that engine: the repository, the revision, the model file (or `--mock`), the alias, the context, the slots and, when given, the KV type and the PLE placement; a vLLM rental builds what it always did. Two settings are new: `carmona.deployment.engine.images` (one digest-pinned image per other kind) and `carmona.deployment.engine.basalt-mock`, which the service refuses to start with outside the profile `test` or `walk`. See [Run on an own machine](operations/own-machine.md), [Configuration](operations/configuration.md) and [the decision](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md).

## 2026-12-16, a public image of the basalt engine

The repository now builds a second engine image, `engine-basalt`, from the pinned basalt 0.8.0 release archive on the pinned CUDA 13.0.2 runtime image. Its entry point checks its arguments, keeps the key out of the process list and the log, and starts basalt; a test mode runs on the CPU. The workflow `engine-image-basalt` tests the entry point, smoke-tests the image before any push, then publishes and attests it like the agent's image. See [CI and shipping](operations/ci.md#the-engine-image-basalt-workflow) and [Run on an own machine](operations/own-machine.md).

## 2026-12-16, the list of engine members that never reach a customer is complete

The list was checked against the response classes of the pinned vLLM release and the newer one, and two members were missing: `ec_transfer_params`, which a plain answer of the pinned release carries as a top-level null, and `weight_versions`, which the newer release puts on a choice and on the last choice of a stream. Both are now taken out like the others, whatever they hold. `usage` and its details, `reasoning`, `tool_calls`, `refusal`, `stop_reason` and `logprobs` stay, and a member nobody has named still passes. A `chat_template_kwargs` that is not an object now answers `chat_template_kwargs must be an object.` and no longer the text about `enable_thinking`, and the 400 for `reasoning_effort` `none` with `enable_thinking` `true` has its text on the pages. See the [API reference](api/reference.md) and [Inference](services/inference.md).

## 2026-12-16, a model search waits for a free place

A catalog read that finds both places of the Hugging Face bulkhead taken now waits for one for up to 5 seconds, where it was refused at once with a 503, so a customer who pauses twice while typing is served when the cold list before them ends. The hub still sees at most two requests at a time and the operations stay a second apart. At most eight reads wait at once (the service does not run on virtual threads), and a read that gets no place in time is the bare 503 as before, with one WARN line that names only the operation. The 12 seconds of a list now count from the moment it was entered, so the wait is part of them. The pages are [the catalog](services/catalog.md), [hardening](architecture/hardening.md) and [resilience](architecture/resilience.md).

## 2026-12-16, a customer can switch thinking off

A request can now turn a model's thinking off, with `reasoning_effort: "none"` or `chat_template_kwargs: {"enable_thinking": false}`, which are one ask. The engine receives exactly the boolean `enable_thinking`, and the answer is expected to hold no thinking; `reasoning_tokens` is 0 when the engine reports it. A model says it has the switch with `reasoning.enable-thinking` (in a registration, `reasoning.enableThinking`), which needs no levels; without it the request is `400 unsupported_parameter` (`This model has no thinking switch.`). `chat_template_kwargs` is no longer dropped without a word: a member other than `enable_thinking`, or a value that is not a boolean, is a 400 too. A limit reached while the model is thinking, `finish_reason` `length` with `content` null, and `content` that starts with line breaks are now said in the reference. See [the request fields](api/reference.md#request-fields) and [Reasoning level](services/inference.md#reasoning-level).

## 2026-12-16, what the engine says about itself never reaches a customer

inference-service now takes `system_fingerprint` (the engine's name, version and build, which vLLM sends set), `prompt_token_ids`, `prompt_text`, `prompt_logprobs` and `kv_transfer_params` out of every answer, and `token_ids` and `routed_experts` out of each choice, in a whole answer and in every stream chunk, whatever they hold. A batch result stores what inference returns, so it is clean too. Everything else passes as the engine sent it, and an answer with none of these members goes out as the same text, not re-serialized. The request side did not change: no client field switches any of them on. See [the chat reference](api/reference.md#response).

## 2026-12-16, a model that thinks answers in `reasoning` and not in `content`

A launch of a model whose chat template makes it think now starts the engine with `--reasoning-parser qwen3`, so the thinking text no longer arrives as the answer: `content` holds the answer, `reasoning` (and `reasoning_content`) the thinking, and `reasoning_tokens` is filled. The same `completion_tokens` are counted and billed. The parser is chosen by the template (an `enable_thinking` switch, or a generation prompt that opens the think block) and only for `qwen3` and `qwen3_moe`; any other model, and any model whose template the hub does not show, is served as before. The deployment's spec keeps it, the agent's flag table has one more row (`--reasoning-parser`, value `qwen3`), and an agent built before it is not refused: the engine is started without the flag. See [what a launch runs](services/catalog.md#what-a-launch-runs), [add a model](services/inference-add-a-model.md) and [ADR 0011](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md).

## 2026-12-16, CI runs the build in three slices beside the stack

The job `build` of the `ci` workflow is replaced by `test-a`, `test-b` and `test-c`, which run `mvn -B verify` on disjoint slices of the modules, and `stack`, which packages the jars without tests and runs the stack and `smoke.sh`. No job waits for another, no step is dropped, and a run takes about 9 minutes where it took about 30. See [CI and shipping](operations/ci.md#the-ci-workflow).

## 2026-12-16, the list hides what the lookup refuses, big configs are read, and one heavy row never fails a search

The model list and search now ask the hub for each row's root file names (`siblings`) and hide a row by the one table of refusals the lookup uses, so a model with a `.py` file in the root, an `auto_map` in its config or its tokenizer's, no root `config.json` or weights, or an image model with no chat template is not shown; the tokenizer's `auto_map` is now also refused by the lookup. A `config.json` is read up to 4 MiB (it was 1 MiB, and a real 30B model's is 1.3 MB), and a body over a cap is `model_not_servable` in words instead of a bare 503. A hub page over 2 MiB keeps the rows that arrived whole, with the cursor after them, instead of failing the whole page. What a list row cannot show (the numbers of `config.json`, file sizes) is still refused in words when chosen. See [the catalog](services/catalog.md#models) and [resilience](architecture/resilience.md).

## 2026-12-16, a machine downloads the model in view, the service chooses the settings, and an image-and-text model is a text chat

The machine agent now fetches a model's files itself before the engine starts (`PUT` and `GET /v1/download/{id}`, with the disk and the memory checked first), and a deployment shows the new state `downloading` with the bytes done and the speed; an agent image built before this is refused with `machine_outdated`. A launch needs no `contextTokens` and no `slots`: `EngineChooser` picks the engine, the key-value type and the settings for the model and the machine, and the offers of the catalog say the same numbers in each machine's `fit`. A gated model is read and downloaded with the customer's own token (the two entries below). The model list now holds the image-and-text models too: one hub request without a task, 48 rows to a request and up to 71 rows to a page, and a row and a lookup carry `readsImages`. A lookup refuses a model whose `pipeline_tag` is neither `text-generation` nor `image-text-to-text`, or that reads images and has no chat template, with `model_not_runnable`, and the numbers of the fit rule come from the `text_config` of the model when it holds the layer count. A model that reads images runs with the engine flag `--language-model-only`, which the agent's flag table allows without a value, so it is a text chat: a message with an image is still refused. See [Catalog](services/catalog.md#models), [what a launch runs](services/catalog.md#what-a-launch-runs), [the download routes](operations/own-machine.md#the-download-routes), [Deployment](services/deployment.md) and [ADR 0011](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md).

## 2026-12-16, a gated model downloads with the customer's own token

The `huggingFaceToken` of a launch is now kept: deployment-service seals it with AES-256-GCM, with the deployment id as associated data and a key derived from `engine_key_seed`, in the column `hf_token_sealed` of that deployment's row. The download request to the agent carries it as `hfToken`, again at a resume, and it is cleared only when the row lands in `ended`. It is never an environment value, part of the idempotency hash, an event, a log line, an error text or an answer, and a token-shaped event detail or engine log line is stored as `invalid` or masked. A token that cannot be opened because the seed changed fails the run with `model_access_denied`. See [Security and privacy](architecture/security.md#the-hugging-face-token-of-a-gated-model), the [download routes](operations/own-machine.md#the-download-routes) and the [launch body](api/reference-usage.md#deployments).

## 2026-12-16, a gated model can be checked with the customer's own token

The lookup of a gated model is no longer the refusal `model_gated`: it is `ok` with the commit and the weights, `gated` true and no numbers of the configuration, because the hub gives those only to an account with access. The offers say `cannot_tell` with the reason `needs_access` for such a model. `POST /organizations/{org}/catalog/models/check` reads the model with the customer's own Hugging Face token (a member of the organization, the token in the body only) and answers the numbers, or the new word `model_access_denied` when the hub refuses the token; the facts, without the token, are kept 30 minutes for that organization, and only the offers of that organization then show real verdicts (the public lookup still reads a gated model with no numbers). `GET /organizations/{org}/catalog/models/smaller` answers up to five smaller versions of a model, for one of the organization's own machines when `offer` names it. A launch of a gated model with no token still answers `model_gated`, now with the text "the model is gated, send the token of an account that has access"; a launch with a token goes on (the entry above). The gateway has two routes more, `catalog-check` and `catalog-smaller`, with the same 20 seconds. See [Catalog](services/catalog.md#check-with-a-token) and [the gateway routes](services/gateway.md#the-route-table).

## 2026-12-10, a member reads what the GPU card shows now

`GET /organizations/{org}/deployments/{name}/gpu` answers the memory used and total, the utilization, the temperature and the power of the card or cards of the deployment's machine, live and never stored. An empty `gpus` with 200 is the answer to every missing reading, an older agent included. The machine agent gains `GET /v1/engine/{id}/gpu`, which runs one fixed `nvidia-smi` command in the engine's container, so a machine needs the new agent image to show numbers. See [the usage reference](api/reference-usage.md#get-organizationsorgdeploymentsnamegpu), [the agent's routes](operations/own-machine.md#the-agents-routes) and [Deployment](services/deployment.md).

## 2026-12-10, a call without max_tokens is not refused for a number we added

A chat call that names no `max_tokens` and no `max_completion_tokens` used to get a 400 from the engine on a model whose `max-output` equals its `context-window` (every deployment with a context of 8192 or less), because the service sent a number that could not fit beside the prompt. That model now gets no `max_tokens` upstream and the engine uses the room that is left; a model whose cap is below its window gets the cap, or the room the estimated prompt leaves when that is less (at least 1). A named value is unchanged. See [the inference service](services/inference.md#the-allowlist) and [the API reference](api/reference.md).

## 2026-12-10, a deployment that never reached the registry stops in 10 seconds

A deployment that never reached the registry has no request to drain, so its engine is now stopped with a grace of 10 seconds and no longer waits out the 660 seconds a served engine gets. The agent's `DELETE /v1/engine/{id}` takes an optional `graceSeconds` from 1 to 660 (absent means 660); an agent image built before this ignores it. The fit rule counts the cold-container overhead of 1.40 GiB, so a launch refuses more models than before. The event of a failed engine keeps the engine's own exception line (500 characters at most), and the agent returns the last 200 lines of the engine's log (`logTail`). See [Deployment](services/deployment.md) and [if the machine goes off](operations/own-machine.md#if-the-machine-goes-off).

## 2026-12-10, engine readers drop an idle connection after 4 seconds

The readers of an engine's `/metrics` and `/v1/models` in inference-service drop a pooled connection after 4 seconds idle, under the 5 seconds the engines keep one, so a socket the engine has closed is never reused. The Reactor Netty client logs of inference-service are off. See [Resilience](architecture/resilience.md).

## 2026-12-10, a deployment stops at zero credit

A launch or a resume at a price above 0 answers 402 `insufficient_balance` ("the prepaid balance is used up") when the balance has run out, or 503 `billing_unavailable` ("the balance could not be read") when it cannot be read. A serving deployment stops at the debit that leaves the balance at 0 or less, with `stateReason` `no_credit`. A top-up restarts nothing. See [Money](data/money.md#stop-at-zero-credit).

## 2026-12-10, machine hours are debited from the prepaid balance

A launched deployment on a machine priced above 0 is debited for the seconds its engine serves, in slices of 5 minutes, each by the internal `POST /billing/machine-hours`, which writes one `usage` entry in the ledger; a price of 0 writes none, and the balance has no floor. `DeploymentOut` gains `costSoFarMicroBrl`, `debitedMicroBrl` and `servedSeconds`, and deployment-service publishes five `carmona_deployment_meter_*` metrics. See [what a deployment costs](services/deployment.md#what-a-deployment-costs), [the usage reference](api/reference-usage.md), [Money](data/money.md) and [ADR 0013](decisions/0013-a-machine-hour-is-debited-by-one-guarded-call.md).

## 2026-12-09, the machine agent's image is published by CI

The image of the machine agent is built, pushed and attested by a workflow of its own, and the runbook pulls it by digest. See [install the agent on the machine](operations/own-machine.md#install-the-agent-on-the-machine), [the agent-image workflow](operations/ci.md#the-agent-image-workflow) and [ADR 0011](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md).

## 2026-12-09, the catalog of machines and models

A customer reads what a launch could use before launching: `GET /catalog/models` and `GET /catalog/models/lookup` for Hugging Face models, and `GET /organizations/{org}/catalog/offers` for the machines, own and market. A market offer is information only, with `rentable` false, and an offer can carry the fit of a model by the rule a launch applies. The gateway takes them on two routes of their own, `catalog` and `catalog-offers`, with 20 seconds. See [Catalog](services/catalog.md) and [ADR 0014](decisions/0014-the-catalog-is-a-package-of-deployment-service.md).

## 2026-12-09, names, e-mails and joined dates in the member list

`GET /organizations/{id}/members` now answers, for every member, the `name`, `email` and `createdAt` (the joined date, UTC) next to the ids and role, and every member sees them for every other member. The names come from account-service in one batch call per page, `POST /accounts/lookup-many` (internal, at most 100 ids); when an account is gone or account-service cannot be asked the row stays and its `name` and `email` are null. Adding a member and changing a role still answer ids and role only. See [the API call](api/reference-console.md), [the organization service](services/organization.md), [the account service](services/account.md) and [Privacy by design](architecture/security.md#privacy-by-design-no-content-anywhere).

## 2026-12-09, change my e-mail

A person moves their login to another address with `POST /accounts/{id}/email-change` and a body `{"email": "...", "password": "..."}`. It answers 202 with no body whether a link was mailed to the new address, the address belongs to another account or it is their own; the link (24 hours, one use) is posted to the public `POST /accounts/confirm-email`, which answers 204 or 400 `invalid_link`, and only then does the login change. A notice with the new address masked goes to the old address at the request, and the other sessions stay open. A wrong password is 403 `wrong_password`; an account has 3 requests an hour, wrong passwords included, and the next one is 429 `rate_limit_exceeded` with the detail "too many attempts, try again later". A password reset cancels a pending change. The gateway takes the first on a route of its own, `account-email-change`, and the second as a fifth path of `account-public`. The console page that receives the link is `/confirm-email?token=...`; in production the mail needs the sender account and the console address of the deployment. See [the console reference](api/reference-console.md), [the account service](services/account.md) and the [route table](services/gateway.md#the-route-table).

## 2026-12-09, the versions of the terms accepted at sign-up

`POST /auth/register` now carries `termsVersion` and `privacyVersion`, and the answer is 400 `terms_required` when either is missing or is not the current label (`carmona.account.terms-version` and `privacy-version`, both `placeholder-1` until the real texts exist), the same for a known and an unknown address. The two labels and the server's moment are kept on the account until its email is verified, then copied to `terms_acceptance` with the channel `self_signup`; an account never verified leaves nothing behind. Public sign-up stays closed. In [the console reference](api/reference-console.md) and [the account service](services/account.md#the-versions-named-at-sign-up).

## 2026-12-09, the credit history

A member reads the ledger of an organization newest first with `GET /billing/organizations/{id}/ledger`: top-ups, grants, adjustments, refunds, and token usage and machine hours summed per UTC day. Each row carries the balance just after it, a filter by `kind`, a range of at most 90 days back and a cursor over one snapshot, so a page never moves when an entry is written between two reads. Only a top-up shows its reference. The gateway takes it on a route of its own, `billing-ledger`, and a read the database cuts at 5 seconds is a 503 with the code `read_timeout`. See [the usage reference](api/reference-usage.md#get-billingorganizationsidledger), [the billing service](services/billing.md#the-credit-history) and the [route table](services/gateway.md#the-route-table).

## 2026-12-09, the requests of every deployment in one read

`GET /usage/organizations/{org}/deployment-requests?from&to&bucket` answers, for any member of the organization, the request count and the series of every deployment that has a request in the range, by the window's parameter rules; the list of deployments needs one call where it needed two per row. The read is all or nothing: when it cannot be computed (over 1,500,000 request records or 60,000 rows of deployment and bucket, a cut statement, a failure) `items` is null and `notComputed` is `{"all": reason}`. A deployment with no request is not listed, and an ended one is while its records last. It has its own gateway route, takes one of the four read permits, and a new index `usage_event_organization_started` serves it. See [the API call](api/reference-usage.md#get-usageorganizationsorgdeployment-requests), [Metering reads](services/metering-reads.md) and [Gateway](services/gateway.md).

## 2026-12-09, the last use of an API key

The key list (`GET /organizations/{org}/api-keys`) answers `lastUsedAt` per key: the last time the gateway checked a request with the key, or null when the key was never used. auth-service stamps it in the key lookup, at most once a minute per key, and the gateway's 60 s cache of that lookup means the value is up to about a minute behind and never ahead. A failed stamp never fails the lookup. See [Console reference](api/reference-console.md), [Auth service](services/auth.md) and [Known gaps](reference/gaps.md).

## 2026-12-09, a body on the login 401

`POST /auth/login` with a wrong password or an unknown email answers 401 with `{"detail":"wrong email or password","code":"invalid_credentials"}` (plus `title`, `status`, `instance`), the same bytes for every cause, an unverified account with a wrong password included. The 401 was empty before. The change is in the account service; the auth service relays the body, and it now calls its callees with Apache HttpClient 5 (`feign-hc5`), because the JDK client of Feign drops the body of a 401 to a POST. The 401 of `POST /auth/refresh` and the 401 of a missing internal token stay empty on purpose. See [the console reference](api/reference-console.md) and [the account service](services/account.md).

## 2026-12-09, launch a model on a machine

An owner or an admin launches a model on a machine of the offers. `GET /organizations/{org}/offers` lists them, and `POST /organizations/{org}/deployments/launch` with an `Idempotency-Key` answers 202 with the new deployment and a `Location`; the same key and body answer 200 with the same row. A deployment now has ten states, a `stateReason` that says why a deployment failed or was stopped by the platform, and an event list at `GET /organizations/{org}/deployments/{name}/events`. Four verbs, `cancel`, `stop`, `resume` and `end`, answer 202 and only write the row. A launch carries no schedule and no idle time, and a body that has one is a 400. The service does the work in steps: it claims the machine, starts the engine through a small agent on the machine, waits for the model, checks the engine and registers it. Every failure and every stop goes through one cleanup path. The deployment keeps no engine key: it derives the key from a seed at each use. There are two more secret files, `engine_key_seed` and `agent_key`, mounted only by the `compose.machine.yaml` overlay, and two counters for the pipeline. See [the API calls](api/reference-usage.md#deployments), [Deployment](services/deployment.md#a-launch), [the engines the platform starts](architecture/security.md#the-engines-the-platform-starts), [run the stack on an own machine](operations/own-machine.md), [ADR 0011](decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md), [ADR 0012](decisions/0012-a-launch-is-a-row-that-a-pull-job-drives.md) and the new [known gaps](reference/gaps-ceilings.md) 48 to 56.

## 2026-12-03, change my name

A person renames their own account with `PUT /accounts/{id}` and a body `{"name": "..."}`: 1 to 256 characters, no control character, surrounding spaces removed, the same rule as sign-up. It answers 200 with the account, 400 `invalid_name` for a name outside the rule and 403 for another account's id, and the new name shows in `GET /auth/whoami` at once. The gateway takes it on a route of its own, `account-rename`, so `account` keeps GET and DELETE and a PUT on the export path has no route. The email cannot be changed by it. See [the console reference](api/reference-console.md), [the account service](services/account.md) and the [route table](services/gateway.md#the-route-table).

## 2026-12-03, a new verification link, and a code on the unverified login

A person whose account is not verified yet asks for a new link with `POST /accounts/verify-email/resend`, one more path on the public `account-public` gateway route. It answers 202 with no body for every address and mails the link (24 hours) only to an existing account that is not verified; an account has at most 3 unspent verification links in an hour, the sign-up link among them, and the mail is sent after the answer, so the mail server's speed does not show in it. Links already mailed stay valid, and the sign-up being closed does not close it. The 403 of `POST /auth/login` for an unverified account now also carries the `code` `email_not_verified`; its status and sentence are unchanged. See [the console reference](api/reference-console.md), [the account service](services/account.md) and the [route table](services/gateway.md#the-route-table).

## 2026-12-03, a refresh that loses a race by seconds still gets a token

`POST /auth/refresh` still rotates the cookie on every refresh, and a spent cookie used again later still ends its session. What changes is the cookie that the last refresh spent less than 10 seconds ago, which is what a second tab or a reload sends (the service cannot tell it from a copy): it used to get a 401 with an expired cookie, which a browser could apply after the winner's cookie and so erase it, or it ended the session. Now it gets a 200 with an access token and no `Set-Cookie`, and the session stays under the winner's cookie. A copy used after those 10 seconds still ends the session. The `session` table gets a nullable `previous_hash` column. See [the console reference](api/reference-console.md), [Auth](services/auth.md) and [the decision log](reference/decisions.md).

## 2026-12-03, the create-key and rotate-key answers carry the dates

`POST /organizations/{org}/api-keys` and `POST /organizations/{org}/api-keys/{id}/rotate` still answer 201 with the secret once, and the body now ends with `createdAt` (an ISO-8601 instant, never null) and `expiresAt` (an instant, or null when the key never expires; a rotated key carries the old key's). `createdAt` is the same instant the list shows for that key. Nothing else changes. See [the console reference](api/reference-console.md#api-keys).

## 2026-12-03, the refusal to erase an account names the organizations

`DELETE /accounts/{id}` still answers 409 `last_owner` and keeps the account while it is the only owner of an organization that is not closed. The body now also has `organizations`, an array of `{id, name}` ordered by id: every organization that is not closed (a suspended one too) where the account is the only owner, so a person is told which ones to hand over or close, all at once. Nothing else changes: the 204 and the other statuses are as before. See [the console reference](api/reference-console.md) and [Organization](services/organization.md).

## 2026-12-03, a deployment says which model it will run

The operator's create of a deployment takes an optional `declaredModel`, a Hugging Face repository (`owner/name`, 200 characters at most, the rule of a connect's repository; a broken one is `400 invalid_request` and nothing is written). Both reads answer it as a new last field, null when the operator said nothing, so a deployment that no engine has connected to has a model to show. A connect, a stop or an end never changes it. The `deployments` schema gets a nullable `declared_model` column and no existing row changes. See [the usage reference](api/reference-usage.md#deployments) and [Deployment](services/deployment.md).

## 2026-12-03, what the live answers say

The API pages now state what the live answers carry: `previousTotals` holds `from` and `to` and `previousRefused` a null `byCode`; `avg` is a key of every percentile group and null outside `duration` and `queueWait`; each stream chunk carries `id`, `object`, `created` and `model`, and a thinking model sends its thinking under `reasoning` and `reasoning_content`; the organization 404 for a stranger has no `code`. No route, field or status changed. See [usage](api/reference-usage.md), [chat completions](api/reference.md) and [the console reference](api/reference-console.md).

## 2026-12-03, a code on the account 400s

Every 400 for an account field or a mailed link now also carries a stable `code` (`invalid_name`, `invalid_email`, `invalid_password`, `invalid_link`; `invalid_page` on the internal list), so a client no longer matches the sentence. The detail texts and statuses are unchanged, and auth-service passes the body on as it came. See [the console reference](api/reference-console.md) and [the account service](services/account.md).

## 2026-12-03, signing out of every device

A signed-in caller ends every session of their own account with `POST /auth/logout-all`, one more path on the `auth` gateway route. The account comes from the access token, so the call needs no cookie and the gateway sends none: auth-service deletes every session row of the account, this one included, expires the cookie and answers 204, also when the account had no session. Access tokens already issued keep working until they expire, at most 15 minutes; the other devices cannot refresh. Like the other session routes it refuses a foreign browser `Origin`. See the [API reference](api/reference-console.md#sessions), [Auth](services/auth.md) and the [route table](services/gateway.md#the-route-table).

## 2026-12-03, an organization can be renamed

The owner renames an organization with `PUT /organizations/{id}`, a gateway route of its own. The name is stripped and has 1 to 256 characters, names are not unique, and a closed organization answers 409 `organization_not_active`. Nothing caches a name, so the call deletes no cached key lookup. See the [API reference](api/reference-console.md#organizations), [Organization](services/organization.md#renaming) and the [route table](services/gateway.md#the-route-table).

## 2026-12-03, the members of an organization through the gateway

The gateway routes the four member calls of organization-service: list and add on `/organizations/{id}/members`, change a role and remove or leave on `/organizations/{id}/members/{idMember}`. The internal role lookup on the same item path stays unrouted. See the [API reference](api/reference-console.md#organizations), [Organization](services/organization.md) and the [route table](services/gateway.md#the-route-table).

## 2026-11-18, what one request leaves behind

Request records (2026-11-15 to 2026-11-18 by commit date; the decisions are dated 2026-11-14) make a deployment's traffic readable. The usage event carries a request's moments (passed on, understood, engine call, first token, last token), the engine's own timing report in three lengths, the reasoning tokens and the time to the first answer token, and a refusal for an organization's own deployment leaves a best-effort record of its own. usage-service answers the reads that sit on those records: a deployment's requests, one request by its id, and a window of numbers that is refused above 1,500,000 records. The gateway passes on how long it held a request in `gateway-held-ms`, and the simulated engine sends vLLM's per-request timing report. The dashboards and alert rules grew with it, and the stack now has 24 alert rules ([Alerts](operations/alerts.md)). See [ADR 0007](decisions/0007-request-records-live-in-the-usage-events-table.md) and [ADR 0008](decisions/0008-refusal-records-are-kept-apart-and-best-effort.md).

## 2026-11-15, the deployment service joins the stack

The deployment pair (`deployment` library and `deployment-service`) is added to the compose stack with its own secret, a Prometheus job and a `ServiceDown` test, and the gateway routes the two deployment reads and a deployment's requests to it. The repository now has 17 modules. usage-service stores the request record's thirteen fields, with their migration and two indexes. See [Deployment](services/deployment.md) and [ADR 0006](decisions/0006-the-deployment-has-a-service-of-its-own.md).

## 2026-11-14, the architecture review

Fourteen review tasks change the structure and not the behaviour. Status and tier become value types, the lane of a request (interactive, flex or batch line) is decided once, the billing window grid has one origin so it stays on the UTC grid in any database session, the credit flag is converged in one loop, and the walk down a failure's causes is written once. One check that CI runs, `docker/check-copies.sh`, keeps the copies of the internal-secret guard equal ([ADR 0010](decisions/0010-no-shared-module-for-the-internal-secret.md)). A request with no tier still throws a `NullPointerException` in three places, left alone because fixing it changes behaviour ([gap 47](reference/gaps.md)).

## 2026-11-13, a model registry, and fixes from a check on the running stack

model-service is added. A model can now be registered while the system runs, and inference-service reads the list every few seconds and tells its leases, its meters and its engine contract check when a model appears, changes or is retired. An organization's own model is priced at 0 per token. The same day that check leads to two fixes in inference-service: a refused oversized body is read to its end and thrown away before its 413 is sent, and a 200 from the engine that is empty, is not JSON or has no `choices` is a 502 that nobody is billed for. See [Model](services/model.md) and [ADR 0004](decisions/0004-models-registered-while-the-system-runs.md).

## 2026-11-12, any model by settings

A model is now settings alone. One that lacks slots, queue, context window or a maximum output within it does not start, and nothing in the backend is named after a model ([ADR 0003](decisions/0003-any-model-by-settings.md)). The request-size limit follows the models' context windows, and the gateway's cap is a setting, 4 MB for every `/v1` request and 32 MB for chat completions. A model can set its own tier limits, timeouts, prefill allowance and message roles, and a client can choose the reasoning level a model lists. Reasoning tokens and the time to the first output are stored with each usage event. Request bodies are held against a byte budget, and a models file can be mounted into the stack.

## 2026-10-24, prompt caching, and repairs to CI

The prompt cache counter is published, with a recording of the hit ratio, the alert `PromptCacheHitRatioLow`, two panels on the SLO dashboard and a [prompt caching page](inference/prompt-caching.md) with the layout contract for prompts. CI is repaired after the MinIO images it used were deleted (the stack now uses a maintained fork), the simulator pin is the same on Windows and Linux, and gateway tests no longer depend on the operating system. The benchmark kit is added as a module.

## 2026-10-23, drains and fleet drills

inference-service gains the gates, guard, health checks, drain and engine contract check of its fleet work. Compose gets an optional fleet overlay with two named simulators, and the smoke test drains every engine replica, expects `engine_unavailable` while drained and checks that a running stream finishes. The alert set grows to twenty, with rules for replica health, an overdue drain, the engine contract and the request guard, each with promtool cases. vLLM now waits for streams on shutdown.

## 2026-10-17, links

Every link points at the `carmonaai` GitHub organization.

## 2026-10-15, the project is renamed Carmona

The package becomes `ai.carmona`, and the config keys, environment variables, metrics, model ids and the cookie follow the new name. The same day the MVP backend steps are pointed at: an internal secret file for billing, organization, account and auth with a smoke check and a CI step, and a required `created` date on every model.

## 2026-10-14, simulator fleet and MinIO overlay

The stack gets a simulator fleet profile, a pinned tools image, scorecard checks and a MinIO overlay. Engines are GPU-only, and development and CI run a simulated engine ([ADR 0002](decisions/0002-gpu-engines-only-simulator-for-dev-and-ci.md)).

## 2026-10-06, the documentation site

The documentation site is published with MkDocs Material, and a second commit adds the two pages it lacked.

## 2026-10-05, fairness, observability and the gateway contract

Admission fairness, observability, the gateway contract, money visibility and the API key lifecycle are reworked.

## 2026-10-04, revenue leaks closed, and flex

Usage becomes durable in compose and a crash check is added. Flex processing lands in inference-service with a smoke check, and a one-page demo console is added for recording walkthroughs.

## 2026-10-03, inference, billing, fairness and the Batch API

The inference skeleton with usage metering, and vLLM on a GPU with the smoke test on both engines. billing-service with credit grants and a 402 when an organization is out of credit. Admission and fairness with a three-tier bench. The Batch API in batch-service, with batch prices. Erasure on close, data export, the access log and request ids, and console sessions with the email flows.

## 2026-10-02, CI, the compose stack and key authentication

CI, the aggregator build, the compose stack, the smoke test and the first module repositories. Organizations, organization-owned API keys, Valkey and `/v1` key authentication.
