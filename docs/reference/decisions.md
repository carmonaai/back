# Decisions

**What was decided, why, and what was rejected instead — with the questions that are still open marked as
open.**

## What it is

This is the decision log: the choices that bind the platform, grouped by area, each with the reason it was made and the alternative that was turned down. The large decisions also have a file of their own under [Architecture decisions](../decisions/index.md), and a row links there when it does. A date in brackets is the day the decision is recorded; a row without one is older than the dated record or has no date on file. The decisions with a record of their own are dated in [Architecture decisions](../decisions/index.md), and the [changelog](../changelog.md) dates the rounds. A decision written down without its reason is useless to the
next engineer, so every row here carries one. The last section lists what is *not* decided, and says so
plainly rather than leaving a silent default in the code.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="dec-title" aria-describedby="dec-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="dec-title">The decision record, and what is still open</title>
  <desc id="dec-desc">Five areas — product, billing rules, identity, engineering and the prototype — each
  send a decided question down into one record that keeps the decision, the reason and the rejected
  alternative. Three questions sit below the record still open: the payment provider, the retention periods,
  and the LGPD questions. Nothing has travelled along those three dotted lines.</desc>

  <defs>
    <marker id="dec-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6"
            orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
    <marker id="dec-arrow-quiet" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6"
            orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>

  <!-- Hops in reading order: the five decided areas, then the three open questions. -->
  <g id="dec-hops">
    <path id="dec-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M88 86 V112" marker-end="url(#dec-arrow-flow)"/>
    <path id="dec-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M238 86 V112" marker-end="url(#dec-arrow-flow)"/>
    <path id="dec-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M388 86 V112" marker-end="url(#dec-arrow-flow)"/>
    <path id="dec-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M538 86 V112" marker-end="url(#dec-arrow-flow)"/>
    <path id="dec-hop5" class="cmn-link cmn-link--flow cmn-dash" d="M688 86 V112" marker-end="url(#dec-arrow-flow)"/>
    <path id="dec-hop6" class="cmn-link cmn-link--quiet" d="M160 164 V196" marker-end="url(#dec-arrow-quiet)"/>
    <path id="dec-hop7" class="cmn-link cmn-link--quiet" d="M380 164 V196" marker-end="url(#dec-arrow-quiet)"/>
    <path id="dec-hop8" class="cmn-link cmn-link--quiet" d="M600 164 V196" marker-end="url(#dec-arrow-quiet)"/>
  </g>

  <!-- Decoration: the halo that breathes behind an open question, never on its text. -->
  <g class="cmn-node cmn-node--soft cmn-pulse" aria-hidden="true" style="--cmn-delay: 0s;">
    <rect x="52" y="188" width="216" height="72" rx="14"/></g>
  <g class="cmn-node cmn-node--soft cmn-pulse" aria-hidden="true" style="--cmn-delay: 0.4s;">
    <rect x="272" y="188" width="216" height="72" rx="14"/></g>
  <g class="cmn-node cmn-node--soft cmn-pulse" aria-hidden="true" style="--cmn-delay: 0.8s;">
    <rect x="492" y="188" width="216" height="72" rx="14"/></g>

  <g class="cmn-node cmn-node--flow" id="dec-product" aria-labelledby="dec-product-label">
    <rect x="22" y="30" width="132" height="56" rx="10"/>
    <text id="dec-product-label" x="88" y="50">Product</text><text class="cmn-sub" x="88" y="68">no free tier</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="dec-billing" aria-labelledby="dec-billing-label">
    <rect x="172" y="30" width="132" height="56" rx="10"/>
    <text id="dec-billing-label" x="238" y="50">Billing rules</text><text class="cmn-sub" x="238" y="68">errors aren't billed</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="dec-identity" aria-labelledby="dec-identity-label">
    <rect x="322" y="30" width="132" height="56" rx="10"/>
    <text id="dec-identity-label" x="388" y="50">Identity</text><text class="cmn-sub" x="388" y="68">cookie, not header</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="dec-engineering" aria-labelledby="dec-engineering-label">
    <rect x="472" y="30" width="132" height="56" rx="10"/>
    <text id="dec-engineering-label" x="538" y="50">Engineering</text><text class="cmn-sub" x="538" y="68">Kafka only later</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="dec-prototype" aria-labelledby="dec-prototype-label">
    <rect x="622" y="30" width="132" height="56" rx="10"/>
    <text id="dec-prototype-label" x="688" y="50">Prototype</text><text class="cmn-sub" x="688" y="68">local, synthetic</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="dec-record" aria-labelledby="dec-record-label">
    <rect x="60" y="112" width="640" height="52" rx="10"/>
    <text id="dec-record-label" x="380" y="132">The decision record</text>
    <text class="cmn-sub" x="380" y="150">decision · reason · alternative</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="dec-payment" aria-labelledby="dec-payment-label">
    <rect x="60" y="196" width="200" height="56" rx="10"/>
    <text id="dec-payment-label" x="160" y="216">Payment provider</text>
    <text class="cmn-sub" x="160" y="234">open · not chosen</text>
  </g>
  <g class="cmn-node cmn-node--soft" id="dec-retention" aria-labelledby="dec-retention-label">
    <rect x="280" y="196" width="200" height="56" rx="10"/>
    <text id="dec-retention-label" x="380" y="216">Retention periods</text>
    <text class="cmn-sub" x="380" y="234">open · with counsel</text>
  </g>
  <g class="cmn-node cmn-node--soft" id="dec-legal" aria-labelledby="dec-legal-label">
    <rect x="500" y="196" width="200" height="56" rx="10"/>
    <text id="dec-legal-label" x="600" y="216">The LGPD questions</text>
    <text class="cmn-sub" x="600" y="234">open · blocks real data</text>
  </g>

  <!-- One packet per decided area, in reading order. The open questions get none. -->
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M88 86 V112'); --cmn-travel: 0.6s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M238 86 V112'); --cmn-travel: 0.6s; --cmn-delay: 0.15s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M388 86 V112'); --cmn-travel: 0.6s; --cmn-delay: 0.3s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M538 86 V112'); --cmn-travel: 0.6s; --cmn-delay: 0.45s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M688 86 V112'); --cmn-travel: 0.6s; --cmn-delay: 0.6s;"></circle>
</svg>
</div>
<figcaption>Five areas of the record send a decided question down into the record, which keeps three things:
the decision, the reason, and the alternative that was rejected. The three questions below are still open, so
no packet travels their dotted lines — the page marks them as undecided instead of choosing for them.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a decision entering the record (solid)</span>
  <span><i class="is-async"></i> still open: nothing has moved along it (dotted)</span>
</div>

1. The record is grouped into five areas, and each area can be read on its own.
2. Every decided question travels into one record that keeps the decision, the reason, and the rejected alternative together.
3. Three questions never arrive — they are still open, and the page labels them as open rather than letting a default stand in for a decision.
4. The payment provider waits for the first customer who pays; the retention periods wait for counsel; the LGPD questions wait for any outside user at all.
5. A decision that is later reversed is edited in place, not deleted: the ceiling it hit is the part the next engineer needs most.

## Where the areas are

The log is split over three pages so that each stays short. The areas are the same five as in the picture.

- **Product** and **Billing rules**: [Decisions: product and billing](decisions-product-and-billing.md).
- **Identity**, **Engineering** and the **Prototype**: below, on this page.
- The choices of the two latest pieces of work, the architecture review and the request records: [Decisions: the architecture review and request records](decisions-rounds.md).
- What is not decided yet: the last sections of this page.


## Identity

| Decision | Why | Rejected alternative |
|---|---|---|
| The refresh token lives in an HttpOnly `__Host-carmona-rt` cookie, not a response body | An XSS can read `localStorage`; it cannot read an HttpOnly cookie. `SameSite=Strict` plus an `Origin` check on the cookie endpoints is the CSRF defence — walked through on [Who is calling](../requests/identity.md) | A refresh token in the JSON body, stored by the console SPA; a cookie without the `__Host-` prefix |
| Sessions end after 7 days idle or 30 days absolute, every refresh rotates the secret, and a reused cookie ends every copy | A stolen cookie is caught by its second use — the one signal a stateless JWT cannot give | Long-lived refresh tokens; a token-family table, when one row per login already answers the question |
| The secret the last refresh spent is still honoured for 10 seconds, with an access token and no cookie (2026-12-03) | Two tabs or a reload send one cookie together, and the second request used to get a 401 with an expired cookie, which a browser can apply after the winner's cookie and so erase it, or it ended the session. Only the hash of the new secret is stored, so no cookie can be handed back. Nothing counts the requests inside the window, so each one that carries the spent secret gets its own 15-minute token and no cookie: a thief who holds only the spent copy gains tokens bounded by time, not by number, and none outlives the window by more than 15 minutes. A thief who rotated first costs more: the honest tab's early arrival no longer ends the session at once, it ends at that tab's next refresh after the window, and the thief keeps a renewable cookie until then. A copy used after the window still ends the session | Accepting the spent cookie once and rotating again (the second cookie would overwrite the first in the browser); a window longer than 10 seconds; leaving the 401 and asking the console to hide it |
| Personal tokens are stored as their SHA-256, creating one takes the account's password, and a token that ends is deleted, not flagged (2026-12-22) | A secret of 256 random bits needs no slow hash; a console session left open must not be enough to make a credential that can live for a year; nothing reads a revoked token, so keeping it would only keep personal data | Storing a revoked state as API keys do; letting the console session alone create a token; caching the lookup, which would let a revoked token work until the entry expired |
| Organizations are created explicitly; a person is not implicitly an organization | The organization is the billing unit, the rate-limit unit and the tenant, and membership has to be an explicit grant with a role | An implicit personal organization created at registration |
| Membership is checked through organization-service on every console request, with no cache | A cached membership is a revoked membership that still works; `/v1` never checks membership at all, because the API key's organization is the identity there | Caching memberships in the gateway; re-checking membership on the inference path |
| The sole owner of an organization that is not closed cannot erase their account: 409 | Erasure would leave an organization with nobody able to own it, and its data with no responsible party | Auto-closing the organization as part of erasure |
| Public registration is closed: the gateway answers `POST /auth/register` with 403 `registration_closed` unless `carmona.gateway.registration-open` is true, which only the test harness sets; an operator opens an account for a customer. Where registration is open it always answers 202, and login answers 403 until the email is verified | Closed sign-up keeps outsiders away from account-service and sends no mail. With it open, a 409 "email already registered" would let anyone probe who has an account, so a known address gets an email instead of a second account | An open sign-up in production; 409 on a known email — the pre-phase-7 behaviour |
| API keys are `cmn_` + 43 base62 characters + a CRC32, SHA-256 at rest with no pepper, at most 50 live keys, an optional expiry where null means never, and rotation as one transaction | The format check costs no I/O, so a malformed key never reaches auth-service; a 256-bit random secret cannot be brute-forced, and a pepper cannot be rotated without reissuing every key | bcrypt on a random secret (slow for no gain); counting expired keys against the 50-key cap, which would let a customer's own expiries lock them out; a hidden maximum lifetime, when a policy belongs in the console |
| An expired key and a revoked key give the same answer: 401 `invalid_api_key` | Nothing on the wire says which of the two it was | A `key_expired` code, which leaks that the key existed |
| An AI client signs in with a personal token that only `/mcp` accepts, and the gateway exchanges it at auth-service for a JWT of 2 minutes on every call, with no cache (2026-12-22) | A revoked or expired token is refused at its next call, and the services behind the gateway keep trusting one kind of JWT | Accepting the token on every route; caching the exchange |
| What a personal token may do is written on each route, by method (`read`, `manage`, `spend`), and a route that says nothing is closed to it (2026-12-22). One thing more is asked inside a tool: scope `spend` for a role other than `member` (2026-12-26) | A new route stays closed until somebody decides, and a test lists every closed route with its reason | A list of forbidden routes, which a new route would slip past |
| A role other than `member` given by `member_set_role` needs scope `spend` (2026-12-26) | An owner or an admin may launch machines. It is checked in the tool, because the route `organization-member` also carries the removal of a member and is told apart by method only | A scope on the route |
| Wrong passwords at sign-in are counted per e-mail and client address, never per account (2026-12-26) | A total per account would let anyone lock the owner out. With Valkey down sign-in goes on without the count, as the gateway's flood brake fails open | A count per account |
| A password reset is answered before its mail is sent (2026-12-26) | The answer is 202 for every address and waits for no mail server, so neither its status nor the time or failure of a send says whether an account exists. A mail that fails never shows in the answer; it shows in the log, by the class of the failure only, and in `carmona.account.mail.failed` | Sending first, and answering 503 when the mail cannot be sent |
| A sign-in begun before the account's sessions were closed opens none (2026-12-26) | The password is checked before the session is stored. A mark for the account in Valkey, kept 2 minutes and timed by Valkey's clock, says when they were closed; with Valkey down sign-in goes on | Closing the sessions once and trusting that no sign-in was on its way |
| Signing out ends the session the cookie names, whatever secret it shows (2026-12-26) | The cookie may hold a secret already replaced, and a refresh already ends a session on a wrong one | Ending it only on the current secret |

## Engineering

| Decision | Why | Rejected alternative |
|---|---|---|
| The gateway is the only public port, and services trust the identity headers it sets and nothing else | One place authenticates, and one place strips the headers a client tried to forge — see [The shape of the system](../architecture/topology.md) | Every service verifying JWTs itself |
| No database in inference-service, and none while a token is generated: admission reads Valkey, the rate buckets and the slot leases. The one database read on the way in is an API key whose cache entry is missing: the gateway asks auth-service, at most once a minute for each key | A token must not wait behind a Postgres write | Admission counters or usage events in Postgres |
| In-flight capacity is held as slot leases in Valkey, so the caps hold across every inference-service replica (2026-10-07) | The counts used to live in each JVM's memory, so every added replica multiplied the caps. A lease expires on its own, so a crashed replica cannot hold slots. [ADR 0001](../decisions/0001-slot-leases-in-shared-store.md) | Pinning each engine replica to one inference-service replica; an external router, which needs Kubernetes |
| A request weighs at most one context window in a replica's token budget (2026-12-24) | A sequence holds no more than the window, input and answer together | The input estimate plus `max_tokens`, which can be more than one sequence holds and refused a request that fits ([Admission](../requests/admission.md)) |
| Engines are GPU-only; development and CI run a simulated engine (2026-10-07) | The CPU engine was a second engine contract that production never serves from. [ADR 0002](../decisions/0002-gpu-engines-only-simulator-for-dev-and-ci.md) | Keeping llama.cpp as the development engine |
| The internal-secret guard is copied into each service that needs it, not shared, and `docker/check-copies.sh` keeps the copies equal (2026-11-14) | A library holds a contract and no behaviour, and a shared module would be an architecture decision of its own. [ADR 0010](../decisions/0010-no-shared-module-for-the-internal-secret.md) | A shared module |
| The five usage routes that only our own services call, and `POST /accounts`, ask for the shared secret; the calls the gateway makes stay open, it never holds it (2026-12-26) | What billing charges from, and the accounts, are written by our own services alone. The secret is one for all, so the services change it together | Relying on the gateway having no route to them |
| mcp-service speaks the Model Context Protocol with one handler of its own and no protocol library (2026-12-22) | It answers a handful of methods, statelessly and in JSON only, for both protocol eras from one list of tools. The Java SDK's clients are test dependencies that prove it, and they need a newer Reactor than Spring Boot manages. [MCP](../services/mcp.md) | The MCP Java SDK in production |
| A chat for a model name inference-service does not know waits for the first read of the list that starts after it, 2.5 s at most; that read is brought forward to no sooner than 1 s after the one before, and at most 8 requests wait at once in one instance (2026-12-23) | A model is registered while the system runs, and its first chat must find it. A read that already runs may have read the list before the model was in it. Without the cap, invented names could fill the gateway's places for the route. [Registered models](../services/inference-registered-models.md#a-name-that-is-not-in-the-list) | A call to model-service for each such request; a 404 at once inside the quiet time, which would still have refused about 2 in 5 of the calls made as a model is listed |
| The download speed measured on a machine rented from Lium is kept for the machine, not for the customer, and every organization reads it; a slow one is listed last among the offers that count the same in the order (a power-limited machine counts 5 % dearer) for a week, never hidden (2026-12-24) | The provider's own figure does not say how long a download will take, and a measurement of ours does | Hiding the slow machine: it may be fast the next day, and the choice stays with the person who rents |
| The speed kept for a machine rented from Lium is the faster of the download's average and the agent's last speed, at most twice the average; a slow rented machine of any provider is given back from the eighth minute, and only while that last speed is below the floor too (2026-12-25). Since 2026-12-26 a download counts from 12 GiB on, ended or not, because a slow one that was cancelled, stalled or failed left no figure and the next customer read the provider's own | The engine image comes in on the same link as the model, so the average alone makes a fast link look slow ([the limits of a run](../operations/rented-machines.md#the-limits-of-a-run)). Ceiling: rows 136 to 139 | The best window alone; naming the image in the download; asking the engine whether the pull still runs |
| The rental image keeps Docker's data on a Lium pod's volume when the pod has one, and a launch at Lium counts for Docker only a share of the disk listed free, `rental.docker-disk-share`, 0.15 as shipped, raised only together with a pin of an image that gives Docker more (2026-12-24) | The volume gets far more of the rented disk than the folder Docker uses by default, and the engine image and the model have to fit where Docker keeps its data. [The disk a model has to fit in](../operations/rented-machines.md#the-disk-a-model-has-to-fit-in) | A second Docker daemon for the volume, which takes the first one's network away |
| Behind the planned removal of a Lium pod no second end is asked of Lium, a time limit may go past the outer end named at the rent, and `rental.extend-past-net=false` is the brake, at every provider (2026-12-24) | Lium drops that outer end when the removal is planned before the pod starts, so more time has to move the removal. Should the provider stop moving it, the brake refuses a limit that, with the grace, would pass the outer end. [More time](../operations/rented-machines.md#more-time) | A second provider end behind the planned removal; the brake as the shipped default, under which no run could buy more time |
| A running machine charged more than a cent an hour above the price it was rented at, or at all above the caller's ceiling, is deleted and its deployment fails `price_changed`; a cheaper one is kept and the run takes its price; a price of 0 or less counts as none said (2026-12-24, the last part 2026-12-31). Of the virtual machines only Runcrate's read says a price | A person approves a price and no dearer machine is kept for it, but what the provider really charges is known only once the pod runs. A lower price is usually the provider's introductory one, which holds for at least as long as the longest limit. [The platform's own total](../operations/rented-machines.md#the-platforms-own-total) | Keeping the dearer machine at its new price; counting a cheaper one at the listed price, which is more than is charged |
| The rental image sets the NVIDIA toolkit to `no-cgroups = true` (2026-12-23) | A pod rented from Lium is itself a container with a user namespace, where the kernel refuses the device rules that the toolkit writes, and no container with a GPU starts. With the setting the toolkit mounts the GPU and writes no rule; the engine runs inside the rented container, so it reaches no device that Lium did not give that one. [TLS mode](../operations/own-machine.md#tls-mode-for-a-machine-reached-over-the-open-internet) | The toolkit's default, with which no engine starts on a rented machine |
| An offer or machine id that starts with a provider's id and a colon is that provider's, a bare uuid of 36 characters is Lium's and any other is a machine of one's own; an id of a provider the service has no client for is unreachable, never gone (2026-12-30) | The ids written while Lium was the only provider stay as they are, and a machine nobody can ask about must not be taken as gone, which would end its count and free its hold | Writing `lium:` before the ids already stored; taking such a machine as gone |
| One class holds the lifecycle of a rented machine and the guards of its money (the row of the run, the mark of an attempt, the look by name, the proof of a delete, the check of the price), and each provider is one client of it (2026-12-30) | A guard written once cannot be left out by the next provider | A lifecycle for each provider |
| Every provider is held to the same money rules: the platform's cap and floors on the all-in price, no second create without a guard against a repeat, a delete sent again and the run billed until the machine is proven gone, a disk that bills kept as long as its machine, a run rounded up to its provider's billing step, and a fault of one provider in a sweep stops only its own (2026-12-30) | Each is money that runs on unseen if one client gets it wrong | Trusting a delete the provider accepted; a create sent again after no answer |
| A type of machine has no id: every offer of one makes a new machine id, which the machine row keeps, and no download speed is kept for it (2026-12-30) | Two deployments on one type then never hold one machine, and a speed kept under one of those ids would never be read again | One id for each type; a speed for each type and region, when it is wanted |
| One read of a provider's list, all its calls together, is given up after 10 s (2026-12-30) | A launch may wait for it, and UpCloud and Hyperstack make three calls for one list | A time limit for each call alone |
| A provider of virtual machines with no agent image set (`rental.vm.agent-image`, one for all of them, empty as shipped) offers and rents nothing (2026-12-30) | No row of a run is then written for a rent that cannot be made | Refusing only at the rent |
| At UpCloud a release stops the server first and deletes it, with its disks and backups, at a later try, and the price list is read as cents: a plan under US$0.10 or over US$20 an hour is not offered (2026-12-30) | UpCloud deletes a stopped server only, and its API does not say the unit of its prices | Leaving the disk behind for the sweep; taking any figure as a price |
| At Verda only the Finnish locations are offered, one SSH key is registered and kept, a 503 for no capacity refuses the rent, and a release deletes the volume for good: it is done once the instance is no longer listed (or is discontinued) and no volume of its name is left, the trash included (2026-12-30) | A volume that is left bills, and one in the trash is still there | Calling a delete done when Verda accepts it |
| At Hyperstack one card in `CANADA-1` is offered, a release deletes and never hibernates, the image with the driver is taken where listed and else the plain one, and a create with no answer is not sent again, although a taken name is refused, until that is proven (2026-12-30) | A hibernated machine still bills, and no call has shown yet that the refusal of a name holds | Hibernating; trusting the refusal of a second name as a guard against a repeat |
| At DigitalOcean only `tor1` and NVIDIA cards are offered, a droplet is made from the plain Ubuntu image and deleted by its id, never by its tag, and the tag and the firewall are made once (2026-12-30) | The driver of its image for AI is older than 595, and a delete by tag takes every droplet of that tag | DigitalOcean's image for AI; a delete by tag |
| At Runcrate only Des Moines, Kansas City and Montreal are offered, the platform calls no firewall there, so the operator opens 7870 and 7871 once, and the end goes with the order and with each extend as a longest run, that of an extend counted from when the machine was made (2026-12-30) | The offers elsewhere look like another provider's machines, the key the platform is to have is not an owner's, and Runcrate takes an end only as a longest run | Taking every place; a key that may change the firewall |
| A chat request takes pictures (PNG, JPEG as `data:` URLs) only for a model whose entry says it reads them: 4 a request, 5 MiB each, 10 MiB in all, 16,777,216 pixels, sides read from the header, nothing decoded or fetched; a batch takes text only (2026-12-31) | No address a customer names is ever fetched, and a body with pictures stays bounded | Fetching `https://` addresses, or decoding pictures in the service |
| An instance takes one body of more than 100,000 JSON values, names and brackets at a time, until its request ends (2026-12-31) | The body budget counts bytes, and a tree costs by the piece: one of 1,000,000 was measured at up to 77 MB | A budget by pieces, or a queue for such bodies |
| For a model that reads pictures, the strings its prompt marks a picture with are neutralised in client text as control tokens are (2026-12-31) | vLLM puts a picture at the first such string of the whole prompt, so a typed one would move it | Refusing the request by default |
| The model list of the catalog takes `author`, not `source` (2026-12-30) | A source is a provider of machines here; one publisher, Unsloth say, is read from Hugging Face with its own author filter | A client, a route or a list of allowed publishers |
| On a machine of one's own the agent stands in front of the engine: the agent runs on the host's network and the engine is published on loopback only (2026-12-24) | The engine's control routes (`/pause`, `/abort_requests` and others) ask no key, and the agent's door passes four routes. The price: while the agent is down or being updated nothing is served, the requests in flight are cut, and a long outage fails the deployment like a lost engine. [The engine's port](../operations/own-machine.md#the-engines-port) | Publishing the engine's port on the private network, with its control routes open to everyone there |
| A power-limited machine counts 5 % dearer in the market's order (2026-12-25) | Its cards run under their maker's power limit, so it is slower. The 5 % is a judgement, not a measurement: enough to put the machine without the limit first among nearly equal prices, too little to hide a clearly cheaper one ([catalog](../services/catalog.md#machines)) | Hiding it; a new field in the answer; a larger share |
| The agent accepts four settings for speed, each within a closed form, and drafting is one fixed text with one digit (2026-12-25) | A `model` member in that text would make the engine load a repository nobody checked, and a cache of conversations in RAM needs its size plus 16 GiB of the machine's memory ([the speed settings](../operations/own-machine.md#the-speed-settings)) | Reading the drafting value as JSON |
| The agent keeps what vLLM compiles in a second volume named after the model cache's, for vLLM only (2026-12-25) | A later start on the same machine of the same model, settings and engine image loads it instead of compiling again. A vLLM engine that had already ended with an exit code other than 0 when it is deleted takes the volume along, because vLLM reads some files there with no try ([watch the cache volume](../operations/own-machine.md#watch-the-cache-volume)) | A volume that is always kept, in which one file cut short by a kill could stop every later start |
| The agent tries a broken pull of an engine image again: 5 tries in all, with waits of 2, 4, 8 and 16 s (2026-12-25) | Giving up costs the rental. The errors that a new try cannot help are listed by name and end at once, since an unknown error text costs 30 s of waits ([the image pull](../operations/own-machine.md#the-image-pull)) | A list of the errors that pass; a new try of the whole rental |
| Every new vLLM engine is started with `--no-enable-extensible-kv-cache`; the agent accepts the switch and never adds it itself (2026-12-25) | vLLM v0.35.0 sizes its conversation cache from what is free after warmup, so a model that fits its cards tightly, and starts on v0.30.0, may not start: one run did not start without the switch and served with it. The switch is written in the deployment's spec, so an older deployment is not given a flag its engine does not know. Ceiling: one run, one model; an agent built before the switch refuses it, and the engine starts without that flag alone ([the speed settings](../operations/own-machine.md#the-speed-settings)). A [change of model](../services/deployment.md#the-change-of-model) sends it only where the new engine runs the image of `engine.image` | The agent adding it to every vLLM start, which v0.30.0 would not start with; new fit rules for the new sizing |
| The vLLM tool-call parser follows the words of the model's chat template, else the `model_type`; the reasoning parser follows the `model_type`, and only for a template that thinks (2026-12-25) | One `model_type` ships JSON, XML or no calls, and a parser chosen from a bare `<think>` answers with nothing ([what a launch runs](../services/catalog.md#what-a-launch-runs)). Ceiling: most pairs never ran (row 135) | A table of `model_type` alone; a reasoning parser from any `<think>` of a template |
| The other new defaults of vLLM v0.35.0 are kept, among them prefix blocks of 64 tokens (2026-12-25) | They are the engine's own, and each one set back is a flag to hold true at the next engine. Ceiling: `cached_tokens` in an answer may be lower than before | Setting the block size back to 16 |
| Driver 595 is asked only of the image in `engine.image`; every other image keeps `rental.min-driver`, 580, of a Lium machine, and asks no driver of a virtual machine (2026-12-25) | That vLLM image is built on CUDA 13.2, and one floor for every kind would drop machines the others run on ([the driver the engine needs](../operations/own-machine.md#the-driver-the-engine-needs)) | One driver floor for every rented card |
| For a change of a deployment's model, the batches made before the new model is ready are answered by the old one and newer ones wait (2026-12-25) | So that no output file holds two models. batch-service has the hold, which ends by itself 2 minutes after the last call; deployment-service sends it at every look from `waiting_batch` on, while the change is open and not cancelled, and releases it when the change ends; a release that fails, and a deployment that leaves by a verb or a failure of its own, leave it the 2 minutes ([batches wait](../services/batch.md#batches-wait-while-a-model-is-changed)) | Answering the rest of a running batch with the new model |
| A deployment changes its model in place, on the machine it has, under a state of its own, `switching_model` (2026-12-25) | The old model serves while the new one is fetched, every accepted request is answered before the switch, and a deployment that said `serving` while it refused requests would be confusing ([ADR 0015](../decisions/0015-a-deployment-changes-its-model-in-place.md)) | A second deployment under another name; stopping the old model and fetching after |
| A change holds the batches from the first hold that batch-service answers, does not switch while the health watch has a miss open, and removes a download that cannot be done from the agent before it ends `failed` (2026-12-25) | No watch runs once the deployment is `switching_model`, so an open miss is settled first; a download left on the agent would keep the machine busy | Switching with a miss open; ending the change and leaving the download |
| The old model's line of what is loaded ends, and its KV size is forgotten, when the engine is to stop; a drained engine is stopped with the 10 second grace (2026-12-25) | Nobody is answered from that moment, and every answer has finished | The long grace of a served engine |
| A change ends `done` in one write, with the new line and the idle time anew; `finishing` has no time limit (2026-12-25) | A registry that is down must not send back a model that started; a refusal does | A time limit on the registration |
| A new model that cannot serve brings the old one back and ends `rolled_back`; a failure on the way back fails the deployment; a cancel while the old engine runs ends `cancelled` (2026-12-25) | The old files and image are on the disk. A registry that refuses the old content at a cancel fails the run, and an engine that is not there in `finishing` is believed as the watch believes it | Failing the deployment at the first failure of the new model |
| Where the machine stays, a stop of any kind cancels the download of the run's newest change of model and frees the machine only once the agent confirms (2026-12-25) | A download left running makes the next launch on that machine answer `machine_busy` | Freeing the machine at once |
| By chat a change of model is allowed on a rented machine; `rental_not_by_chat` stays for a launch and a resume (2026-12-25) | A change rents nothing | Refusing a change on every rented machine |
| A change of model keeps what the customer set by hand, the context before the slots, and remembers what could not be kept (2026-12-25) | The customer need not set it again at every change. A context that is too short makes requests fail, and fewer slots only make them wait | Choosing all three anew at each change |
| A change of model settles the GGUF file before it looks at the customer's numbers (2026-12-25) | A number that was kept must never pick a bigger file | Picking the file with the kept numbers |
| A driver that cannot be read does not refuse a change of model (2026-12-25) | An unknown is no refusal, and the old model comes back when the new engine does not start | Refusing whenever the driver is not known |
| A `503` [`model_switching`](../services/inference.md#what-the-service-refuses) asks the caller to come back after half of what is left, 5 to 60 seconds, and the batch worker leaves that model alone for 10 seconds at most (2026-12-25) | The time left is a guess and the change can end well before it: no one wait is now longer than a minute. The worker is the platform's own caller, and right after a release inference-service may only not have read the registry yet ([batches wait](../services/batch.md#batches-wait-while-a-model-is-changed)) | All that is left, up to 120 seconds |
| A launch drafts with the model's own head only for `qwen3_5` and `qwen3_5_moe` on one card, never on two or more, and only where the context still fits beside it (2026-12-26) | The three `qwen3_5` models measured on one card gained, and so did Qwen3.6-35B-A3B (`qwen3_5_moe`) in full precision ([the figures](../services/catalog.md#what-a-launch-runs)); the same model in FP8 on two cards read 151 to 152, 402 to 393 and 762 to 731 tokens a second at 1, 4 and 16 users, without and with drafting. The customer is asked nothing, and context, slots, model and precision stay as they were ([what a launch runs](../services/catalog.md#what-a-launch-runs)). Ceiling: [row 145](gaps-ceilings.md) | Drafting on every model that has the config key; lowering the context to make room for it; a switch for each deployment |
| A launch on one card of a rented machine whose listing says its RAM keeps the KV cache in that RAM too: half of the share that goes with the card less 8 GiB, at most 40 and none under 16 (2026-12-26) | Two runs gained: the first token of a long prompt sent again came after 0.29 s against 1.85 s without the cache on a 96 GB card with 40 GiB, where the first pass cost nothing, and after 0.94 s against 1.19 s the first time on a 24 GB card with 22 GiB ([the figures](../services/catalog.md#what-a-launch-runs)). On the 24 GB card, 20 questions about words planted in long prompts were all answered right with the cache and without it. 40 is the largest size measured; half the RAM and 8 GiB stay for the page cache of the weights and the engine, which nobody measured. Context, slots, model and precision stay, and the customer is asked nothing. Ceiling: [row 152](gaps-ceilings.md) | A cache on two or more cards or on a machine of your own (neither measured, and the RAM of your own is not known); a question at a launch |
| A vLLM launch that names no `slots` opens one for every 4,096 tokens of nine tenths of the room up to 16, and one for every 16,384 up to 62 where that is more, a dense `qwen3_5` like every other model (2026-12-26; the dense family 2026-12-27) | Measured once (vLLM 0.35.0, one 96 GB card, Qwen3.6-35B-A3B in full precision, `fp8`, context 131,072), 64 slots against 16: at 64 users 1,624 tokens a second against 868 and a first word after 1.1 s against 21.4 s, the same at 16 users, about as many KV tokens held (1,740,344 against 1,758,549) and a start of 74 s against 72 s. At 64 slots the engine held about 27,000 KV tokens a slot; a Qwen3.5-4B that drafts at 39 slots on a 24 GB card held about 15,000, and with more than 16 slots nobody has measured less. That run is why a `qwen3_5` is no longer held back for drafting: at 64 users, drafting at 16 slots gave fewer tokens a second than 39 slots with or without drafting. 62 and the default queue of 2 are the 64 connections one engine takes | 16 slots for every model (the rest of a large room's users wait); 4,096 tokens a slot up to 64 (far less room a slot than was ever measured) |
| The time with no answers of a change of model grows with the size of the new model for `vllm`: 200 s plus 5 s for each 10^9 bytes of weights (2026-12-26) | A fixed 170 s was less than half of what a large model took, and most of the time, the engine's warm-up, does not depend on the size | A fixed figure for each engine kind; learning it from the rows of `model_swap`, which are still too few ([row 125](gaps-ceilings.md)) |
| After a launch, a resume or a change of model that ends `done` the platform asks the engine for one answer of at most 256 tokens and shows its speed; the request is in no usage record (2026-12-25) | A customer sees what one user gets on the card without sending anything ([the speed of the engine](../services/deployment.md#a-launch)). Ceiling: [row 144](gaps-ceilings.md) | Billing it or listing it among the requests; waiting for it before `serving`; asking again after a failure |
| On one card the fit counts vLLM's own part as 1.40 GiB plus 7 % of the weights (2026-12-25) | A large model was called fitting and did not start. The share was 5 % until a card was seen to need 2.65 GiB of engine part for 18.00 GiB of weights, where 5 % counts 2.30. Two or more cards and GGUF files are counted as before ([recorded ceilings](gaps-ceilings.md)) | 1.40 GiB on every card whatever the weights; 5 % of the weights |
| A vLLM model whose key projection has a bias runs with `--kv-cache-dtype auto` on every card (2026-12-25) | An FP8 key-value cache ruins the answers of models with a large key bias: published runs show Qwen2.5 models answering at chance. Calibrated scales did not cure it where they were tried, and leaving the first layer at 16 bit did not restore every model. The platform serves what was picked, so a silent loss of quality is a fault. The cache of such a model holds about half the tokens ([what a launch runs](../services/catalog.md#what-a-launch-runs)) | `fp8` for every model on Ampere and later; refusing these models; leaving one layer at 16 bit |
| An organization holds at most 64 of the inference route's 96 places on each gateway replica, each until its call ends (2026-12-26) | Places stay free for other organizations; 64 is what inference-service opens to one engine address as shipped | One limit for the route and no share |
| The calls that need no token are counted by client address, whatever token they carry (2026-12-26) | One list serves the security chain and the flood brake, so a caller's own token buys no faster try at a password or a mailed link | Counting such a call by the account of its token |
| A caller that takes nothing is found by no write being taken, and its connection is closed with no error frame (2026-12-26) | Nothing more reaches that caller, so a frame would only wait behind the others | A deadline on each write, which also counts the wait behind the frames queued before it and ended a caller that was reading |
| What is read from an engine with a limit of L bytes is held in at most L / 256 lines and pieces; one event of a stream has a fixed 1 MiB and 4,096 (2026-12-26) | Each is an object of its own however small, so a limit in bytes alone does not say what is held. A tool call's arguments may arrive as one long event | A limit in bytes alone |
| The public model list may be empty while the model registry is on (2026-12-26) | An installation shows a customer only what its operator runs. Without the registry the service does not start then, and an installation that wants no public model also registers none without an owner; the developer stack keeps its one | A new setting that switches the public models off |
| Every action of another repository is named by its full commit, and `docker/check-copies.sh` fails on one that is not (2026-12-26) | A tag can be moved and a commit cannot, and the workflows hold a token that reads the modules | Tags, or a bot that keeps the pins up to date |
| The test jobs of `ci` are read from the files, and `docker/pick-modules-test.sh` fails when a module or an integration test class is in no job or in two (2026-12-26) | Three slow modules have jobs of their own and the rest are dealt to two, so a new module is tested without anybody editing a list | A list of modules for each job, kept by hand |
| `ci` keeps the simulated engine's image in the Actions cache under a hash of `docker/sim/`, with no `restore-keys` (2026-12-26) | A run takes only an image built from the same files, and a branch cannot write `main`'s cache | Building it in every run |
| An answer of a machine's agent is held to 256 KiB, and only the read of its engine to 2 MiB (2026-12-26) | Read as a tree, a small JSON answer can cost about 30 times its bytes. The engine read carries the tail of the log, 200 lines of 4 KB, which must still be read | One cap of 2 MiB for every answer |
| The usage event of a caller that takes nothing is not marked for it (2026-12-26) | The closed connection fails the writes still pending, so the signal of the end already says it: `cancelled` where the engine's stream was still being read, `error` where it had failed, `ok` where it was read to its end | A mark on the request, set before the connection is closed |
| Kafka only when an event gets a second consumer; until then usage goes to a Valkey stream with a consumer group and an append-only file | A broker for one consumer is a system to operate for no benefit, and a killed inference-service loses nothing: the relay is a plain HTTP consumer that already existed. Kafka later is a one-to-two-day move | An in-memory buffer sent over HTTP, which lost events on a crash; Kafka, an outbox and Spring Modulith now — see [Abandoned ideas](abandoned.md) |
| One Git repository per module: 18 submodules under `api/` | A library and its service version independently, and CI can point at their merge commits in order | A monorepo; publishing the libraries to GitHub Packages |
| Java 25 LTS, Spring Boot 4.1, Spring Cloud 2025.1, Jackson 3, Testcontainers 2 | 25 is LTS and inside the range Boot 4.1 documents (17–26) | Java 27, which is outside that range and not LTS |
| gateway-service and inference-service set `netty.version` and `reactor-bom.version` over their parent's (2026-12-23) | The reactor-netty of Boot 4.1.0 could leave a request on a kept-alive connection unanswered, and these two are the services with a Netty server. Both properties are needed together, and both go when the parent is 4.1.2 or later | A new Spring Boot for every module in the same change |
| Append-only ledger and price table, enforced by database triggers | A trigger refuses UPDATE, DELETE and TRUNCATE with no role or grant management to keep in sync | Separate database roles — deferred, with a named ceiling |
| The gateway's flood brake is one Lua script in Valkey, and it fails **open** on a Valkey failure | Replicas share one rate instead of multiplying it, and `retry-after` is the real refill time; flood protection is not the last line of defence, so a Valkey blip must not become an outage | Per-replica memory, which is still the fallback when Valkey is down; failing closed on flood protection |
| Waiting requests are ordered by their organization's virtual token counter, and a paying tier waits up to `admission-wait` (1.5 s) for a slot | One organization cannot hold every slot of its tier while another waits, and the instant 429 punished a paying tier for a race at start-up; trial, flex and batch lines are still refused at once because they are the traffic to shed | A second cap; DRR across replicas, which needs Kubernetes; an instant 429 for everyone |
| Flex usage is recorded as mode `batch` | The batch lane is already priced and already reported, so no usage or billing migration was needed | A `flex` mode of its own |
| A request's bucket settlement is written before its usage event and its metrics | The settlement is the correction the next request from that organization sees; with the event first, a second request could arrive before the refund | Emitting the event first |
| No personal data in logs, in usage or in the ledger: ids and counts only, checked by a canary in the smoke test | LGPD by design is cheaper than retrofitting it, and a prompt in a log is a prompt in a backup | Scrubbing later |
| Ponytail mode: the least code that works, a `ponytail:` comment naming the ceiling, one runnable check behind non-trivial logic | The ceiling is the part a later engineer needs, and a comment is where they will read it | Writing the general version first |

## Prototype

| Decision | Why | Rejected alternative |
|---|---|---|
| Local only: synthetic data, no outside users; hosting deferred | Nothing real is at stake while the shape is still moving, and hosting is a decision with legal consequences — [Running it locally](../operations/running.md) says what the stack actually is | Renting a cloud GPU and a hosted environment first — see [Abandoned ideas](abandoned.md) |
| The engine runs on one local GPU | It needs no hosting, and the numbers it produces size the prototype's caps | A cloud GPU from the start |
| vLLM runs with `--gpu-memory-utilization 0.78` and `--kv-cache-dtype fp8` | A GPU that is also used by other programs on the machine has less memory than its size says, and 0.90 refuses to start; with bf16 the KV cache could not hold one 4096-token request. Ceiling: published runs show an FP8 KV cache ruining models whose key projection has a large bias and costing a few points on others. The model of the compose GPU engine (Qwen3-4B-Instruct-2507 in 4-bit AWQ) has no such bias, and a launch sends `fp8` only to a model without one ([what a launch runs](../services/catalog.md#what-a-launch-runs)). That file itself was not measured; what was measured is Qwen3-4B in 16 bit, another checkpoint, on a CPU emulation of the cache and not on a card: its accuracy on a multiple-choice test in English and Portuguese did not change beyond its error | 0.90 utilisation, which refuses to start; bf16 KV, which cannot serve a full-length request |

## Still open

Nothing below has been chosen, and each blocks a named thing. Two further decisions are deferred rather than open, because the work that needs them does not exist yet: **hosting and GPU** (a GPU inside the country avoids a cross-border transfer; abroad needs ANPD standard contractual clauses) and **the platform** (Kubernetes with KEDA, nginx at the edge).

| Open question | What it blocks | Where the options stand |
|---|---|---|
| Payment provider, and an NFS-e invoicing provider | Taking money from anyone: credit today comes from a staff grant | Efí (Pix-native, webhooks over mTLS), Mercado Pago (HMAC-signed webhooks) and Stripe (Pix, invite-only) all sign their webhooks; Asaas sends only a token. Whichever is chosen, the webhook is a hint and the charge is re-fetched before credit is given |
| Retention periods for accounts, usage, batches and the access log | Any promise made in a customer contract | To confirm with counsel. The access log is already kept 184 days for Marco Civil art. 15, usage partitions 90 days, batch files 7 days as shipped (`carmona.batch.file-retention`) |
| The LGPD questions | Any outside user at all | Whether Carmona counts as a small agent (which doubles an incident deadline unless the processing is high-risk), whether inference is high-risk processing, and the Marco Civil access-log duty: all three are counsel questions, not engineering ones |

## Why it is like this

The expensive part of a project is not the code — it is knowing why the code is shaped that way six months
later. Three habits follow from that:

- **The rejected alternative is part of the decision.** "The Batch API is hidden in production" is a fact; "the Batch API is hidden in production because it was listed with the
  launch's non-goals" is a decision, and only the second one says when to revisit it.
- **Open is written as open.** The payment provider, the retention periods and the legal questions are marked
  undecided rather than quietly resolved by whichever default was convenient. A default nobody chose is the
  most expensive kind of decision, because nobody knows to revisit it.
- **The record is maintained.** Two decisions changed after review and both are still visible: the output
  bucket now sets `max_tokens` aside at admission, and usage events now go through a durable Valkey stream.

## What would change it

Most rows carry a ceiling in their *why* column, and each ceiling names its own trigger. The shortcuts with a
real trigger are collected on [Known gaps](gaps.md) and [Abandoned ideas](abandoned.md): separate database
roles when the database is shared, Kafka when an event gets a second
consumer, a `flex` mode of its own when flex needs its own price or
report, and a maximum API key lifetime if a customer asks for a policy.

## Where to look

- [Price.java](https://github.com/carmonaai/back/blob/main/api/billing/src/main/java/ai/carmona/billing/Price.java) — the one implementation of the money arithmetic, shared by the debit job and the customer summary.
- [Admission.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Admission.java) — where the tier share, the organization cap and the virtual token counter actually meet.
