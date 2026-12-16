# Catalog

## What it is

The catalog is what a customer can look at before a launch: the machines that can be offered and the models that exist. It is public information read from the sites that publish it, and nothing of it is stored.

It is a package of [deployment-service](deployment.md) with no table of its own ([ADR 0014](../decisions/0014-the-catalog-is-a-package-of-deployment-service.md)). Five calls (four `GET`s and one `POST`) reach it through the gateway ([routes](gateway.md#the-route-table)), with a console token only: an API key is a 401.

| Call | Caller | Answers |
|---|---|---|
| `GET /organizations/{org}/catalog/offers` | a member of the organization | the machines, the state of each source and, when a model is named, whether it fits each machine |
| `GET /catalog/models` | any signed-in account | one page of the models of Hugging Face |
| `GET /catalog/models/lookup` | any signed-in account | one model, with the facts a launch reads |
| `POST /organizations/{org}/catalog/models/check` | a member of the organization | one model read with the customer's own Hugging Face token: the facts of a gated model ([below](#check-with-a-token)) |
| `GET /organizations/{org}/catalog/models/smaller` | a member of the organization | up to five smaller versions of a model ([below](#smaller-versions)) |

## The reads

| Call | Parameters |
|---|---|
| offers | `model` (`owner/name`) and `revision` (a branch, tag or commit), both optional; `context`, 1 to 2097152, 4096 when left out |
| models | `q`, 200 characters at most; `task`, `text-generation` (the default, and the only one: another value is a 400; it is no longer sent to the hub, see [Models](#models)); `sort`, `trendingScore` (the default), `downloads` or `createdAt`; `cursor`, the `next` of the page before, 2000 characters at most and no control character |
| lookup | `id` (`owner/name`, each part 1 to 96 characters of letters, digits, `_`, `.` and `-`) and `revision` |
| check | the body `{"id", "revision", "huggingFaceToken"}`: `id` and `revision` as the lookup's (`revision` may be left out), `huggingFaceToken` is `hf_` and 20 to 200 letters and digits |
| smaller | `id` and `revision` as the lookup's; `offer`, optional, the id of one of the organization's own machines (`own:...`: a market offer is a 400) |

A call with no `id-account` is a bare 401. A value out of range or a rule broken is a 400 `invalid_request`, answered before anything outside is asked, so a caller who is not a member of the organization still reads the 400. Then the membership: a stranger, or an organization nobody knows, gets organization-service's own 404 with its text and no code (the offers, the check and the smaller versions; the list and the lookup need an account and no membership). The check and the smaller versions ask for the membership first, so a stranger reads the 404 whatever the body or the query says, and a token is never looked at for a caller who is not a member. The model reads, the check and the smaller versions answer a bare 503 when Hugging Face gave no usable answer (a list page: to its first request; a check: a hub that answers 429 too) or both places of the bulkhead are taken. The offers answer a 503 only when organization-service or the database fails: a price site that is down, or a Hugging Face that does not answer for the model asked, never fails them, and the state of each source says so. A model that cannot be launched is a 200 with its refusal word. The gateway waits 20 seconds.

## Machines

The offers answer holds the exchange rate (`fxMicroBrlPerUsd`, `fxAsOf`, `fxSource`, all null until a rate was read), the `offers` and the `sources`. Money is micro-BRL and micro-USD an hour, as a whole number. Every offer has:

| Field | Meaning |
|---|---|
| `id`, `source` | `own:<machine id>` for a machine the platform runs, `<source>:<the source's id>` for a market offer; `source` is `own`, `lium` or `runcrate` |
| `provider`, `rental`, `hostClass`, `reliability` | the market vendor, `on-demand` or `spot`, `datacenter` or `community`, and a score from 0 to 100: null on an own machine, and the score is set by one source only |
| `gpuName`, `gpuCount`, `gpuMemoryGb`, `country`, `place` | the machine; the memory is of one GPU, and a field a source does not say is null |
| `available` | true, false or null when the source does not say; on an own machine false while a deployment holds it or when it did not answer within a second |
| `pricePerHourMicroBrl`, `pricePerHourMicroUsd` | an own machine's price as configured, 0 when nobody priced it; a market offer's price in both, the reais null until a rate was read |
| `seenAt` | when the source was read (now, for an own machine) |
| `rentable`, `notRentableReason` | whether a launch can name this `id`, and why not |
| `fit` | set only when `model` was asked ([below](#does-a-model-fit)) |

The order is own machines first, then the market's by `pricePerHourMicroUsd`, then by `id`.

**A market offer is information:** `rentable` is false, `notRentableReason` is `market_price_only`, and a launch that names its id is refused with 422 `offer_unknown`. A client treats a null `rentable` as not rentable. The reason is in the launch: it names only a machine the platform runs itself (`DeploymentService.launch` asks `provider.offer(id)`, which knows the own machines only), the platform has no way to rent at the price sites, and a launch never reads the catalog.

### The sources

| Source | `id` | `kind` | What it lists | Lifetime |
|---|---|---|---|---|
| [Lium](https://lium.io) | `lium` | `gpu` | one offer for each executor, the whole machine, priced per GPU; `community` hosts; the only `reliability` score; `spot` when the site's tier says so | 30 minutes |
| [Runcrate](https://www.runcrate.ai) | `runcrate` | `gpu` | one offer for each machine size of a card, at the lowest price of one GPU times the count; `datacenter`, `on-demand`, no country and no place | 30 minutes |
| [PTAX](https://www.bcb.gov.br) | `bcb-ptax` | `fx` | the central bank's selling rate of the dollar: the last bulletin of today in Brasilia, or of the first earlier day that has one, seven days counted in all | 12 hours |

Each source has a `state`: `loading` (no attempt has ended), `ok`, `stale` (the last read failed, or the records are older than their lifetime), `error` (it failed and nothing was ever read) or `off`. `count` is the records kept and `unmapped` the cards dropped because no row of `catalog/gpus.json` names their GPU. A card under 16 GB is dropped as well. A source that is not in `CatalogSources.MARKET_SOURCES` is `off`, and with none in it the catalog lists only the own machines and reads no rate.

A price is the site's own decimal times 10^6, half up, as micro-USD; micro-BRL is the rate times that, half up once, and null until a rate was read. There is no markup.

## Does a model fit

`fit` has a `verdict` (`fits`, `does_not_fit` or `cannot_tell`), `neededGib` and `budgetGib` (GiB, two decimals, the verdict taken before the rounding) and a `reason`: the refusal word that a launch would answer, null when it fits. When the model's facts were read, it also says what a launch would run on this machine: `engine`, `engineReason`, `settingsOrigin`, `contextTokens`, `slots` and `kvCacheDtype` ([below](#what-a-launch-runs)). The rule is the launch's own, `ModelFacts.fits`, at the key-value width that the same chooser gives this machine:

- needed GiB = (weights bytes + 2 x layers x kvHeads x headDim x width x context) / 2^30 + 1.40 (`OVERHEAD_GIB`). The width is 1 byte (`fp8` key-value cache) on a card that `catalog/gpus.json` tags `ampere`, `ada`, `hopper` or `blackwell`, and 2 bytes (`auto`) on every other card: `turing`, `volta`, `pascal`, `other`, a row with no tag, and a card the table does not know. An own machine gets `fp8` only when the name its agent reports is a name or an alias of a row of the table.
- budget = `gpuMemoryGb` x `gpuCount` x the memory fraction: the configured one for an own machine, 0.90 for a market one (`MARKET_FRACTION`), on which no engine runs.
- It fits when needed is at most the budget. A context above the model's `maxPositions` is `does_not_fit` with `context_too_large`, and that is read first.
- `cannot_tell` carries the refusal word of the model (`model_not_found`, `model_not_servable`, `model_needs_own_code`, `model_not_runnable`, `architecture_unsupported` or `model_facts_incomplete`) and `budgetGib` only. The word for an architecture the engine cannot load is the short one here, `architecture_unsupported`; a lookup and a launch say `model_architecture_unsupported`. A gated model whose numbers are not read (nobody of the organization has [checked it with a token](#check-with-a-token) in the last 30 minutes) is `cannot_tell` with the reason `needs_access`, and after the check it has a real verdict.
- `fit` is null when no model was asked, or when Hugging Face did not answer.

A refusal is sure, and a pass is not a proof. A pass can still make the engine contract check `capacity` read 0 ([EngineContractMismatch](../operations/alerts.md#enginecontractmismatch)): that check warns above the capacity ratio (0.8 by default) of the engine's KV-cache tokens, and this rule refuses only what surely does not fit. The four numbers are read from one place: the `text_config` of `config.json` when it is an object that holds the layer count (the image-and-text and hybrid models keep their language model there, and a size at the top may be a projector's), else the top; each by its standard name, and by the older names of gpt2 style configs when the standard one is missing; a model that gives no key-value head count has as many as attention heads. When `layer_types` is listed, only its full-attention and sliding-window layers count (a linear-attention layer holds no cache). A sliding-window layer counts as full attention, and so does a model with latent attention, so such a model is counted larger than the engine holds: the launch refuses more models than it needs to. The overhead is the figure of a cold start ([recorded ceilings](../reference/gaps-ceilings.md)).

### What a launch runs

One class, `EngineChooser`, picks what a model runs on a machine: the engine, its image, the key-value type and the settings. The lookup, the verdict above and the launch all call it with the same facts and the same machine, so the verdict a customer reads is the numbers the launch applies, and the launch is the authority: it applies the fit rule to what it chose before it writes a row. The customer never names an engine or an image.

- **Engine.** `vllm` with the one configured image, `engineReason` `engine_vllm_default`.
- **Key-value type.** `fp8` or `auto` as above; `kvCacheDtype` says which.
- **Images.** A model that reads images (`readsImages`, [below](#models)) is served as a text chat: its engine starts with `--language-model-only`, so no image tower is built and the memory goes to the text model. The fit rule still counts every weight file the machine downloads, the tower's included, so it refuses a little more than the engine needs.
- **Settings.** `settingsOrigin` is `tested` for a model at a commit on a machine of that memory and GPU count whose context and slots were measured on a live engine (`engine/tested-pairs.json`, one pair), and `automatic` for everything else. An automatic context is the least of the model's `maxPositions`, 32768, the stack's launch ceiling and the room, cut down to a multiple of 1024. The room is the budget less the weights and the 1.40 GiB overhead, in key-value tokens, and only nine tenths of it is used (`SETTINGS_MARGIN`), so the fit rule stays the hard bound. Below 2048 tokens the model leaves no room: `contextTokens` and `slots` are 0, and a launch that asked for neither is refused with `model_does_not_fit`. Automatic slots are the room divided by the context, from 1 to 4. A context or slots that was asked for is kept as it is.
- **In the offers**, the context is the `context` parameter, so `contextTokens` repeats it and `slots` is what the room allows at that context.

## Models

A hub page is 48 rows (`HUB_LIMIT`), and a page of the list holds every row kept from it, so up to 48 when no row is hidden. Below 24 kept rows (`MIN_FILL`) the next hub page is read too, and 71 rows (23 kept, then one full hub page) is the most. A row has the popularity fields of `CatalogModelOut` (`pipelineTag`, `downloads`, `likes`, `trendingScore`, `createdAt`, `gated`, `parameterCount`), `readsImages` and no `sha`, `status` or other fact field. A repository whose id holds `tiny-random`, `random-tiny` or `dummy` is dropped.

The list asks the hub only for models with safetensors weights (`filter=safetensors`), 48 to a request (`HUB_LIMIT`), and names no task: the hub cannot ask for two tasks at once, so one stream holds every task and the service keeps the rows whose `pipeline_tag` is `text-generation` or `image-text-to-text`. It also asks for each row's `siblings` (the names of its root files), and it hides every other row and every row a machine could not serve with the same table of refusals as the lookup ([below](#models)): one with another `pipeline_tag` or none, one with code of its own (a `.py` file in the root, or an `auto_map` in its config or in its tokenizer's), one with no `config.json` or no safetensors file in the root, one made for MLX, a draft model, one whose first architecture is not in the list of the approved engine image, one the hub sent no config for, and a model that reads images and shows no chat template. A gated model goes through the same table and stays in the list, with `gated` true. What a row cannot show is the numbers of `config.json` and the sizes of the files: such a model stays in the list and is refused in words when it is chosen (`model_facts_incomplete`, or `model_not_runnable` for an image model that only a `vision_config` marks).

A page that has fewer than 24 rows left is filled from the next hub page, up to four hub pages (`MAX_HUB_PAGES`) and 12 seconds after the first request started (`REFILL_BUDGET`); each of those requests waits for its second like any operation. The rows kept from the last hub page read are all returned, so a page holds 71 rows at most (23 kept, then one full hub page of 48), and `next` is the cursor of that last hub page, or null when the hub has no more. A page can be empty and still have a `next`: four hub pages of models that cannot be served are not the end of the list. A hub that fails after the first request gives what was read, with the `next` of the last good page; a failure on the first request is the bare 503. A hub page whose answer is longer than 2 MiB (a few rows carry a configuration of megabytes) keeps the rows that arrived whole, and one more paced request for the same page with `limit` set to their number gives the cursor after them, so no row that could be read is lost and one heavy row never ends a page in a 503; a first row that is over the cap alone is skipped alone. A page of rows that all fit never pays the extra request. A page that refills just inside the 12 seconds can then hold its place for about 26 seconds (12, two requests of 6 and their waits), longer than the 20 seconds the gateway waits: the gateway answers its own timeout and the service keeps the page 10 minutes, as it does for the smaller versions.

A lookup is two requests: the API, then `config.json` at the pinned commit. Its `status` is `ok`, with `sha`, `weightsBytes`, `modelType`, `layers`, `kvHeads`, `headDim`, `maxPositions`, `fileFormat` (`safetensors`), `engine` (`vllm`), `engineReason` and `settingsOrigin` (`automatic`: a lookup has no machine, so the numbers of the settings come with the `fit` of the offers) and, for a model that reads images, `readsImages` true (null for any other, never false), or the refusal word, and a refused model has `id` and `status` only. A gated model is read with no token: it is `ok` with `sha`, `weightsBytes`, `modelType` and `gated` true, and its `layers`, `kvHeads`, `headDim` and `maxPositions` are null, because the hub gives the configuration of a gated model only to an account that has access. A model that is not gated has `gated` null. A model reads images when its `pipeline_tag` or one of its tags is `image-text-to-text`, or its configuration holds a `vision_config`; a list row has no configuration, so it says so from the tags alone, and so does a gated model read with no token. The service serves such a model as a text chat only.

The refusal words, in the order the API answer is read: `model_not_found` (unknown, private or disabled), `model_not_servable` (no `config.json` or no safetensors file in the root, or a root file the machine would refuse to fetch: a name the machine's file rule does not allow, a file that is not a weight file and is above 1 GiB, or more than 500 files to download, or a `config.json` above 4 MiB or an API answer above 2 MiB), `model_needs_own_code` (an `auto_map` in the config or in the tokenizer's configuration, or a `.py` file in the root), `model_not_runnable` (a model made for the MLX runtime, a draft model, one whose `pipeline_tag` is not `text-generation` or `image-text-to-text` (a model with no tag is not refused for that), or one that reads images and has no chat template, which is looked for in the tokenizer's or the processor's configuration and in the root files `chat_template.jinja` and `chat_template.json`: a text model is not asked for one), `model_architecture_unsupported` (the first architecture the config names is not in the list of the approved engine image, `engine/vllm-v0.30.0-architectures.json`, or none is named) and `model_facts_incomplete` (a size or a number of the configuration is missing). A lookup never says `model_gated`: a gated model is `ok` as above, and `model_gated` is the word of a launch of a gated model, which carries no token. The check adds `model_access_denied` ([below](#check-with-a-token)). `weightsBytes` is the size of what the machine downloads: the safetensors files, and the `.json`, `.txt`, `.model`, `.jinja` and `.tiktoken` files of the root, never a folder. A `consolidated.safetensors` beside shards holds the same weights again, so it is left out and the weights are counted once; alone, it counts.

## Check with a token

`POST /organizations/{org}/catalog/models/check` reads one model as the account that owns a Hugging Face token. It is for a gated model, whose configuration the hub gives only to an account that accepted the model's licence. The body is `{"id": "owner/name", "revision": null, "huggingFaceToken": "hf_..."}`; the token has the shape of a Hugging Face token (`hf_` and 20 to 200 letters and digits) or the call is the 400 `invalid_request`, whose text is fixed and never repeats what was sent.

The answer is the lookup's, with the numbers of the model: `status` `ok` with `layers`, `kvHeads`, `headDim` and `maxPositions` when the token reads the configuration, else the refusal word. `model_access_denied` says the hub refused the token for this model (the token is wrong, or its account has no access to the model); every other word is the lookup's. A model that is not gated is read as a lookup reads it and the token goes nowhere. A hub that does not answer, answers 429 or is busy is a bare 503, and nothing is kept.

The token goes in the body of this call, to the service, and from there in one `Authorization: Bearer` header on the one request that reads `config.json` of a gated model. It is on no other request (the API request and the list never carry it), in no URL, no log line, no error text and no answer, no redirect is followed, and the service never stores it. What stays after a check that read the numbers is the facts, without the token: they are kept 30 minutes for that organization, that model and that revision, so the offers of that organization (the machine table) show the real verdicts of the model. Another organization's offers do not, and the lookup, which is public and has no organization, never reads the kept facts: for everybody it still reads a gated model with no numbers, as above. A refusal and a failure are kept for nobody, and a check never reads or writes the public lookup cache.

## Smaller versions

`GET /organizations/{org}/catalog/models/smaller?id=owner/name` answers up to five models that are smaller than the one asked, as a page: `items` (each is a lookup's answer with `parameterCount`) and `next` always null. They come from the models the hub lists as quantized from this one (`base_model:quantized:<id>`, text generation, safetensors), the most downloaded first; only the first six of that list are read, each as a lookup, and one stays when its weights are fewer bytes than the model's.

With `offer`, the id of one of the organization's own machines, a version stays only when a launch on that machine would run it with some context (the same rule as the offers' `fit`), so a gated version whose numbers are not read does not stay. Without `offer` a gated version stays, with its weights and no numbers. A model with no smaller version, a model the lookup refuses, and a list the hub has nothing in are an empty `items` with 200; a hub that does not answer for the model, for the list or for the first version it reads is a bare 503 (a failure on a later version gives the versions kept so far); an `offer` that is not an own machine of this service (a market offer, an unknown id) is the 400.

A read starts no further Hugging Face request after 12 seconds from its start (`REFILL_BUDGET`), so a page can hold fewer than five rows because time ran out, and it is kept like any other for 10 minutes per model, revision and offer. A page cut short by a hub that fails on a version after at least one was kept is returned and not kept.

## Freshness and limits

- **Price lists** are kept 30 minutes and the rate 12 hours. A source whose read failed is tried again after 5 minutes, and keeps its last good records meanwhile. The refresh is lazy: a read starts the refresh of each source that is due, on two threads of the catalog's own, one refresh for a source at a time, and never waits for it. The first read after a start holds only the own offers, and each source that is on has `state` `loading`. A client reads `sources[].state`; while one is `loading`, it reads again in a few seconds.
- **A price site** gets 15 seconds a request and may answer 8 MiB at most (`CatalogSources.Http`). No redirect is followed.
- **Hugging Face** gets 6 seconds a request, 2 MiB for an API answer (`HuggingFaceReads.API_CAP`) and 4 MiB for `config.json` (`ModelFacts.CONFIG_CAP`), with no retry and no redirect. A lookup whose body is over a cap is `model_not_servable` (kept 5 minutes like any refusal), never a 503; a list page over its cap keeps its whole rows, as above. An instance starts one operation a second (a lookup or a check is one, its two requests are not spaced; each hub request of a list refill is paced like a lookup; a smaller-versions read is one for the list and one for each version it reads) and runs two at a time, and a list page that refills starts no further hub request after 12 seconds from its first one, but a request that starts just before that still has its 6 seconds, so a page whose hub pages all fit holds its place for up to about 19 seconds (12, the 6 of a request and the first wait of the pacer), inside the 20 seconds the gateway waits, and a page over the 2 MiB cap for up to about 26 seconds (the extra paced request, [above](#models)), past them; the next is told at once, with a 503. A smaller-versions read can take longer than the 20 seconds: it reads a base model (up to two requests), a list and up to six versions, and a version that starts just before the 12 seconds still has its two requests of 6 seconds. When the hub stalls like that the gateway answers its own timeout and the read ends in the service, which keeps the page 10 minutes, so the same call a moment later is served at once.
- **Caches** keep a lookup 6 hours, a refusal 5 minutes, a list page and a smaller-versions page 10 minutes and the facts of a check 30 minutes (for the organization that checked), 300 keys each. A failure is never kept.

The ceilings ([Known gaps](../reference/gaps.md)): no throttle of its own for an account (the gateway's flood brake counts these calls like any other), no single flight for a key, so two customers who ask one cold key both read it, and caches that belong to a replica.

## Why it is like this

The catalog stores nothing, so it has no table and needs no service of its own; it sits in deployment-service, which already reads a model's facts and refuses a launch. Its permits are separate from the launch's, so a catalog read cannot starve the pipeline or refuse a launch. The fit rule is the launch's, so the console shows the server's verdict and does no arithmetic of its own. A market offer is information because nothing here rents at a price site. The alternatives are in [ADR 0014](../decisions/0014-the-catalog-is-a-package-of-deployment-service.md).

## What would change it

- **A new source** is a class and a name in `MARKET_SOURCES`.
- **A throttle for an account**, once one customer's reads crowd the two places.
- **A stored copy** of the lists, if a site's answer is needed when it is down, or if replicas should share a cache.

## Where to look

- [CatalogResource.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/CatalogResource.java): the five calls and what each refuses.
- [CatalogCheckIn.java](https://github.com/carmonaai/back/blob/main/api/deployment/src/main/java/ai/carmona/deployment/CatalogCheckIn.java): the body of a check; its `toString` prints neither the token nor the model.
- [CatalogOffers.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/CatalogOffers.java): the offers, the prices and the fit.
- [CatalogSources.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/CatalogSources.java): the sources and their freshness.
- [HuggingFaceReads.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/HuggingFaceReads.java): the model reads, the check, the smaller versions, the bulkhead and the caches.
- [ModelFacts.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/ModelFacts.java): the fit rule.
- [CatalogOfferOut.java](https://github.com/carmonaai/back/blob/main/api/deployment/src/main/java/ai/carmona/deployment/CatalogOfferOut.java): the fields of an offer.
