# Prompt caching: what the first measured run settles

This page is the open half of [Prompt caching](prompt-caching.md). That page gives the layout contract for a
customer. Here are the probes that will say how the cache behaves on the engine the platform runs, and the arithmetic
of what a hit ratio is worth. Until the probes have run, the claims marked `[UNVERIFIED]` there stay marked.

## What the first measured run settles

The first measured run is the first one on a real GPU engine, run from the runbook in `bench/`. Three probes run in the
step where prefix caching is on, and each prints a verdict.

| Probe | Verdict | What changes on the layout page |
|---|---|---|
| `bench/workload/probe_prefix_divergence.py`: change one place at 1, 10, 50, 90 and 99 percent of a 32k prefix | `exact_prefix` | nothing; the cost of a change is everything after its block |
| | `all_or_nothing` | rule 3 becomes absolute: per-request text inside the shared part costs all of it |
| | `early_bust` | a change loses more than the blocks after it; the measured loss replaces "from the first changed block" |
| | `no_cache` | the contract still holds for any engine, but this page's cost and capacity claims lose their premise |
| `bench/workload/probe_burst_cold.py`: 8 identical cold 32k requests at once | `computed_n_times` | add burst advice: send one request, wait for its first token, then send the rest |
| | `partial` | burst advice only if the probe's `single_flight_priming` answer is `yes`; otherwise none |
| | `deduplicated` | no burst advice |
| `bench/perf/probe_decode_roofline.py`: decode speed at 1 to 32 streams | `kernel_path_suspect`, `memory_bound_as_modelled`, `above_model` | nothing in the layout; it says whether the decode ceiling used to size a card can be trusted |

The divergence probe also estimates the block size of rule 6. The probes print the verdict words above.

## What the hit ratio is worth

A card that serves long prompts spends its time on prefill, so how many such requests it can take scales as
1 / (1 − hit ratio): every token read back is a token not computed. The table is that arithmetic and nothing
else.

| Prompt cache hit ratio | Share of the prompt still computed | Prefill capacity, against hit ratio 0 |
|---|---|---|
| 0 | 100% | 1x |
| 0.4 | 60% | 1.7x |
| 0.6 | 40% | 2.5x |
| 0.9 | 10% | 10x |
| 0.97 | 3% | 33x |

**This is an upper bound from prefill alone, pending the first measured run.** The hit ratios are unmeasured on this engine, and
if the cache does not work on this model the ratio is 0 and the first row applies. The table also leaves out
the limits that bite first in the top rows: peak simultaneity, cold-start bursts, the time decode takes, and
above all the cache's own memory, which holds only a limited number of long prefixes at once. Past that number
old prefixes are evicted, the hit ratio falls, and the top rows are out of reach. The layout on this page
decides which row a customer is on; it does not lift those limits. Figures for a particular card are not
published here.

## Where to look

- [Prompt caching](prompt-caching.md) — the layout contract, what the platform measures and what it promises.
- `bench/` of the workspace, beside the backend repository — the probe scripts named above.
