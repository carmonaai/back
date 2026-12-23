# Carmona

**The backend of an OpenAI-compatible inference service for Brazil, with prepaid credit in BRL.**

Carmona is eleven Spring Boot services that take a request from an API key to a model engine, count what it used, and
bill it against a prepaid balance. This site is for the engineers who run it, call it or change it, and it is
written for a reader who has the repository open beside it. Every page names the code behind its facts, and the
pages on gaps and on what is not built say plainly what is missing.

## What do you want to do?

<div class="grid cards" markdown>

-   **Run it on my machine**

    ---

    [Run the stack](start/run-locally.md) takes you from a clone of the repository to a running stack and a
    passing smoke test, with a simulated engine and no GPU.

-   **Make a first call**

    ---

    [Make your first call](start/first-call.md) sends a chat completion with `curl`, streams one, and finds the
    request in the usage numbers.

-   **Look up an API route**

    ---

    The [API overview](api/index.md) covers keys, errors and limits; the reference pages list every route with its
    request and its answer.

-   **Understand the request path**

    ---

    [The path of a request](requests/index.md) follows one `POST /v1/chat/completions` from the socket to the last
    token, in six steps. [The shape of the system](architecture/topology.md) draws the whole stack.

-   **Operate it**

    ---

    [Operations](operations/index.md) holds the [alerts](operations/alerts.md) and what to do when one fires, the
    [settings of every service](operations/configuration.md), the scripts, and [troubleshooting](operations/troubleshooting.md).

-   **See what is not built**

    ---

    [What is not built](reference/not-built.md) and the [known gaps](reference/gaps.md) list what is missing or
    deferred on purpose, and why.

-   **Read the decisions**

    ---

    The [decision records](decisions/index.md) keep each large choice next to its reason and the options that were
    turned down.

-   **See what changed**

    ---

    [What changed](changelog.md) lists the rounds of work that reached `main`, newest first.

</div>

## One request, end to end

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="hero-title" aria-describedby="hero-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="hero-title">A request crossing the platform</title>
  <desc id="hero-desc">A client sends an API key and a request to the gateway, which authenticates it and
  forwards it with identity headers to the inference service; the inference service admits it, calls the
  engine, and streams tokens back the same way. When the request ends, usage is reported asynchronously to
  the metering service, and later priced into a ledger in billing.</desc>

  <defs>
    <marker id="hero-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
    <marker id="hero-arrow-accent" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
    <marker id="hero-arrow-money" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
  </defs>

  <!-- Hops, in reading order: 1 request, 2 forward, 3 call, 4 response.
       One asynchronous hop (usage) follows, then the money hop. -->
  <g id="hero-hops">
    <path id="hero-hop1" class="cmn-link cmn-link--flow cmn-dash"
          d="M130 108 H236" marker-end="url(#hero-arrow-flow)"/>
    <path id="hero-hop2" class="cmn-link cmn-link--flow cmn-dash"
          d="M376 108 H472" marker-end="url(#hero-arrow-flow)"/>
    <path id="hero-hop3" class="cmn-link cmn-link--flow cmn-dash"
          d="M612 108 H672" marker-end="url(#hero-arrow-flow)"/>
    <path id="hero-hop4" class="cmn-link cmn-link--accent cmn-dash"
          d="M708 136 V156 H306 V136" marker-end="url(#hero-arrow-accent)"/>
    <path id="hero-hop5" class="cmn-link cmn-link--quiet"
          d="M580 136 V204 H366" marker-end="url(#hero-arrow-flow)"/>
    <path id="hero-hop6" class="cmn-link cmn-link--money"
          d="M291 232 V252 H100 V232" marker-end="url(#hero-arrow-money)"/>
  </g>

  <!-- Clients -->
  <g class="cmn-node cmn-node--entry cmn-node--soft" id="hero-client"
     aria-labelledby="hero-client-label">
    <rect x="30" y="80" width="100" height="56" rx="10"/>
    <text id="hero-client-label" x="80" y="100">Client</text>
    <text class="cmn-sub" x="80" y="118">SDK or app</text>
  </g>

  <!-- The public edge -->
  <g class="cmn-node cmn-node--flow" id="hero-gateway" aria-labelledby="hero-gateway-label">
    <rect x="236" y="80" width="140" height="56" rx="10"/>
    <text id="hero-gateway-label" x="306" y="100">Gateway</text>
    <text class="cmn-sub" x="306" y="118">the only public port</text>
  </g>

  <!-- The inference service -->
  <g class="cmn-node cmn-node--flow" id="hero-inference" aria-labelledby="hero-inference-label">
    <rect x="472" y="80" width="140" height="56" rx="10"/>
    <text id="hero-inference-label" x="542" y="100">Inference</text>
    <text class="cmn-sub" x="542" y="118">admit, relay, meter</text>
  </g>

  <!-- The engine -->
  <g class="cmn-node cmn-node--accent" id="hero-engine" aria-labelledby="hero-engine-label">
    <rect x="672" y="80" width="72" height="56" rx="10"/>
    <text id="hero-engine-label" x="708" y="100">Engine</text>
    <text class="cmn-sub" x="708" y="118">vLLM</text>
  </g>

  <!-- Metering -->
  <g class="cmn-node cmn-node--flow" id="hero-usage" aria-labelledby="hero-usage-label">
    <rect x="216" y="176" width="150" height="56" rx="10"/>
    <text id="hero-usage-label" x="291" y="196">Usage</text>
    <text class="cmn-sub" x="291" y="214">what was consumed</text>
  </g>

  <!-- Money -->
  <g class="cmn-node cmn-node--money" id="hero-billing" aria-labelledby="hero-billing-label">
    <rect x="40" y="176" width="120" height="56" rx="10"/>
    <text id="hero-billing-label" x="100" y="196">Billing</text>
    <text class="cmn-sub" x="100" y="214">what it costs</text>
  </g>

  <!-- Payloads, one per hop -->
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M130 108 H236'); --cmn-travel: 1.1s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M376 108 H472'); --cmn-travel: 1.1s; --cmn-delay: 0.3s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M612 108 H672'); --cmn-travel: 1.1s; --cmn-delay: 0.55s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5"
          style="offset-path: path('M708 136 V156 H306 V136'); --cmn-travel: 1.8s; --cmn-delay: 0.9s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M580 136 V204 H366'); --cmn-travel: 1.6s; --cmn-delay: 1.5s;"></circle>
  <circle class="cmn-packet cmn-packet--money cmn-travel" r="4.5"
          style="offset-path: path('M291 232 V252 H100 V232'); --cmn-travel: 1.6s; --cmn-delay: 2.1s;"></circle>

  <!-- Labels, above everything, each on its own plate, at least 6 units from every node -->
  <rect class="cmn-label-plate" x="138" y="82" width="90" height="16" rx="4"/>
  <text class="cmn-label" x="183" y="94">key + request</text>
  <rect class="cmn-label-plate" x="386" y="82" width="78" height="16" rx="4"/>
  <text class="cmn-label" x="425" y="94">forward</text>
  <rect class="cmn-label-plate" x="622" y="82" width="40" height="16" rx="4"/>
  <text class="cmn-label" x="642" y="94">prompt</text>
  <rect class="cmn-label-plate" x="404" y="160" width="120" height="16" rx="4"/>
  <text class="cmn-label" x="464" y="172">tokens, streamed back</text>
  <rect class="cmn-label-plate" x="410" y="186" width="126" height="16" rx="4"/>
  <text class="cmn-label" x="473" y="198">usage event, at the end</text>
  <rect class="cmn-label-plate" x="135" y="256" width="120" height="16" rx="4"/>
  <text class="cmn-label" x="195" y="268">sealed window, priced</text>
</svg>
</div>
<figcaption>Steps 1 and 2 carry the request inward and step 3 asks the engine for an answer; step 4 brings the
tokens back along the same path. Step 5 reports usage once the request has ended, and step 6 turns a sealed
window into a ledger entry. Only the gateway is reachable from outside the network.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a request travelling (solid)</span>
  <span><i class="is-accent"></i> a response (dashed)</span>
  <span><i class="is-async"></i> an asynchronous hop (dotted)</span>
  <span><i class="is-money"></i> money moving (dashed, gold)</span>
</div>

1. **The client sends an API key and a request** to the gateway, the only service with a published port.
2. **The gateway resolves the key**, checks the organization's credit flag, strips every identity header the
   client sent, and forwards the request with headers of its own.
3. **Inference admits the request** against a rate budget and a share of the engine's slots, then asks the
   engine for an answer.
4. **The tokens come back** down the same path as they are generated, to a client that may still be waiting.
5. **When the request ends, usage is reported** asynchronously: an event carrying ids and token counts, never
   the prompt or the answer.
6. **Later, a sealed window becomes money**: billing prices it and writes a ledger entry against a prepaid
   balance in micro-BRL.

Notice what is absent from that path: no database is touched while a token is being generated, and no service
other than the gateway is reachable from outside. Those two facts shape most of the pages that follow.

## The system in one paragraph

Eleven Spring Boot services and seven shared libraries front a model engine: vLLM on a GPU, or a simulator in
development and CI ([ADR 0002](decisions/0002-gpu-engines-only-simulator-for-dev-and-ci.md)). A customer
authenticates with an API key, and every request is admitted against a rate budget and a share of the engine's
slots before it can reach the model. While it runs, its usage is written to a durable stream; when it ends, that
usage becomes an event, the event becomes a sealed five-minute window, and the window becomes a ledger entry
against a prepaid balance in micro-BRL. If the balance runs out, a flag in Valkey turns the next paid request into a
402. Nothing in that sentence touches a prompt: the platform stores ids and counts, never content.
