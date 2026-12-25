# Libraries

## What it is

Seven of the eighteen modules under `api/` are libraries: `auth`, `account`, `organization`, `model`, `deployment`, `usage` and
`billing`. Each one holds an `XController` Feign interface (`api/deployment` holds two) and the `In`/`Out` records that cross the
wire, so that a caller and the service implementing it compile against one definition of the contract.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 378" role="img" aria-labelledby="lib-title" aria-describedby="lib-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="lib-title">The seven contract libraries and every service that depends on them</title>
  <desc id="lib-desc">Seven libraries on the left, eleven services on the right, with one line per dependency
  and no line running back from a service to a library it does not use. The only library-to-library
  dependency is the auth contract using the account contract. Deployment-service and organization-service each
  use more than their own library.</desc>
  <defs>
    <marker id="lib-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>
  <!-- Hops in reading order: the auth contract, the account contract, the organization hub, usage and
       billing, and last the one library-to-library edge. -->
  <g id="lib-hops">
    <path id="lib-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M380 76 H390 V98 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M380 76 H400 V128 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M380 108 H410 V134 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M380 140 H420 V106 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop5" class="cmn-link cmn-link--flow cmn-dash" d="M380 140 H430 V140 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop6" class="cmn-link cmn-link--flow cmn-dash" d="M380 140 H440 V166 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop7" class="cmn-link cmn-link--flow cmn-dash" d="M380 140 H450 V192 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop8" class="cmn-link cmn-link--flow cmn-dash" d="M380 140 H460 V224 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop9" class="cmn-link cmn-link--flow cmn-dash" d="M380 140 H470 V262 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop10" class="cmn-link cmn-link--flow cmn-dash" d="M380 172 H480 V198 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop11" class="cmn-link cmn-link--flow cmn-dash" d="M380 172 H490 V230 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop12" class="cmn-link cmn-link--flow cmn-dash" d="M380 204 H500 V236 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop13" class="cmn-link cmn-link--flow cmn-dash" d="M380 204 H510 V204 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop14" class="cmn-link cmn-link--flow cmn-dash" d="M230 76 H205 V108 H230" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop15" class="cmn-link cmn-link--flow cmn-dash" d="M380 140 H530 V294 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop16" class="cmn-link cmn-link--flow cmn-dash" d="M380 236 H520 V294 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop17" class="cmn-link cmn-link--flow cmn-dash" d="M380 268 H535 V326 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop18" class="cmn-link cmn-link--flow cmn-dash" d="M380 76 H392 V166 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop19" class="cmn-link cmn-link--flow cmn-dash" d="M380 108 H412 V160 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop20" class="cmn-link cmn-link--flow cmn-dash" d="M380 204 H502 V170 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop21" class="cmn-link cmn-link--flow cmn-dash" d="M380 140 H532 V332 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop22" class="cmn-link cmn-link--flow cmn-dash" d="M380 236 H525 V320 H540" marker-end="url(#lib-arrow)"/>
    <path id="lib-hop23" class="cmn-link cmn-link--flow cmn-dash" d="M380 204 H514 V316 H540" marker-end="url(#lib-arrow)"/>
  </g>
  <g class="cmn-node cmn-node--entry cmn-node--flow" id="lib-auth" aria-labelledby="lib-auth-label"><rect x="230" y="62" width="150" height="28" rx="10"/><text id="lib-auth-label" x="305" y="76">api/auth</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-account" aria-labelledby="lib-account-label"><rect x="230" y="94" width="150" height="28" rx="10"/><text id="lib-account-label" x="305" y="108">api/account</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-organization" aria-labelledby="lib-organization-label"><rect x="230" y="126" width="150" height="28" rx="10"/><text id="lib-organization-label" x="305" y="140">api/organization</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-usage" aria-labelledby="lib-usage-label"><rect x="230" y="158" width="150" height="28" rx="10"/><text id="lib-usage-label" x="305" y="172">api/usage</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-billing" aria-labelledby="lib-billing-label"><rect x="230" y="190" width="150" height="28" rx="10"/><text id="lib-billing-label" x="305" y="204">api/billing</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-model" aria-labelledby="lib-model-label"><rect x="230" y="222" width="150" height="28" rx="10"/><text id="lib-model-label" x="305" y="236">api/model</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-deployment" aria-labelledby="lib-deployment-label"><rect x="230" y="254" width="150" height="28" rx="10"/><text id="lib-deployment-label" x="305" y="268">api/deployment</text></g>
  <g class="cmn-node cmn-node--soft" id="lib-gateway" aria-labelledby="lib-gateway-label"><rect x="540" y="24" width="170" height="28" rx="10"/><text id="lib-gateway-label" x="625" y="38">gateway-service</text></g>
  <g class="cmn-node cmn-node--soft" id="lib-inference" aria-labelledby="lib-inference-label"><rect x="540" y="56" width="170" height="28" rx="10"/><text id="lib-inference-label" x="625" y="70">inference-service</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-auth-service" aria-labelledby="lib-auth-service-label"><rect x="540" y="88" width="170" height="28" rx="10"/><text id="lib-auth-service-label" x="625" y="102">auth-service</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-account-service" aria-labelledby="lib-account-service-label"><rect x="540" y="120" width="170" height="28" rx="10"/><text id="lib-account-service-label" x="625" y="134">account-service</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-org-service" aria-labelledby="lib-org-service-label"><rect x="540" y="152" width="170" height="28" rx="10"/><text id="lib-org-service-label" x="625" y="166">organization-service</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-usage-service" aria-labelledby="lib-usage-service-label"><rect x="540" y="184" width="170" height="28" rx="10"/><text id="lib-usage-service-label" x="625" y="198">usage-service</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-billing-service" aria-labelledby="lib-billing-service-label"><rect x="540" y="216" width="170" height="28" rx="10"/><text id="lib-billing-service-label" x="625" y="230">billing-service</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-batch-service" aria-labelledby="lib-batch-service-label"><rect x="540" y="248" width="170" height="28" rx="10"/><text id="lib-batch-service-label" x="625" y="262">batch-service</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-model-service" aria-labelledby="lib-model-service-label"><rect x="540" y="280" width="170" height="28" rx="10"/><text id="lib-model-service-label" x="625" y="294">model-service</text></g>
  <g class="cmn-node cmn-node--flow" id="lib-deployment-service" aria-labelledby="lib-deployment-service-label"><rect x="540" y="312" width="170" height="28" rx="10"/><text id="lib-deployment-service-label" x="625" y="326">deployment-service</text></g>
  <g class="cmn-node cmn-node--soft" id="lib-mcp" aria-labelledby="lib-mcp-label"><rect x="540" y="344" width="170" height="28" rx="10"/><text id="lib-mcp-label" x="625" y="358">mcp-service</text></g>
  <!-- One packet per library, on the edge to the service that implements it. -->
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M380 76 H390 V98 H540'); --cmn-travel: 1.2s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M380 108 H410 V134 H540'); --cmn-travel: 1.2s; --cmn-delay: 0.3s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M380 140 H440 V166 H540'); --cmn-travel: 1.2s; --cmn-delay: 0.6s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M380 172 H480 V198 H540'); --cmn-travel: 1.2s; --cmn-delay: 0.9s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M380 204 H500 V236 H540'); --cmn-travel: 1.2s; --cmn-delay: 1.2s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M380 236 H520 V294 H540'); --cmn-travel: 1.2s; --cmn-delay: 1.5s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M380 268 H535 V326 H540'); --cmn-travel: 1.2s; --cmn-delay: 1.8s;"></circle>
  <rect class="cmn-label-plate" x="230" y="2" width="150" height="16" rx="4"/><text class="cmn-label" x="305" y="14">start here: the contract</text>
  <rect class="cmn-label-plate" x="540" y="2" width="170" height="16" rx="4"/><text class="cmn-label" x="625" y="14">and who depends on it</text>
  <rect class="cmn-label-plate" x="168" y="84" width="36" height="16" rx="4"/><text class="cmn-label" x="186" y="96">uses</text>
</svg>
</div>
<figcaption>Every line runs from a contract to a service that compiles against it, and none runs back. The
packet on each library's own line marks the service that implements it; the travelling dashes on the rest show
the same direction, from the contract to its consumers. The three grey nodes have no incoming line at all, and
the one short edge on the left is the only place where a library uses another library.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a compile-time dependency, contract to service (solid, dashes travelling)</span>
</div>

1. **Read left to right.** A line means the service on the right has this library on its classpath; there is no
   line from a service back to a library, and no cycle anywhere in the graph.
2. **`api/auth` is the entry point of this diagram** — the one library that itself depends on another, because
   `AuthController.whoami` returns an `AccountOut` from `api/account`.
3. **`api/organization` has seven consumers besides its implementer**, the most of any library, because a membership
   check is needed wherever an organization's data is read or written, and model-service and deployment-service ask
   whether an owner is closed. organization-service in turn uses three other contracts: `api/account` to add a member by
   email, `api/auth` to clear cached keys, and `api/billing` to open a balance.
4. **`api/usage` and `api/billing` do not depend on each other.** Their *services* do: usage-service reads
   billing's prices to explain a charge, and billing-service reads usage's sealed windows to make one.
   deployment-service also compiles against `api/billing`, to debit the machine time of a run and to read
   whether an organization is out of credit before a launch.
5. **`gateway-service`, `inference-service` and `mcp-service` have no line at all.** None has a library, so no service
   compiles against them. deployment-service calls one route of inference-service with a client of its own
   ([below](#the-services-with-no-library)).
6. **Each packet travels the line from a library to the service that implements it** — `api/auth` to
   auth-service, `api/organization` to organization-service, and so on for the other five.
7. **`api/model` has two users: model-service, which implements it, and deployment-service, which calls it to register
   and retire an engine, and to mark a change of model.** inference-service reads the registry with a client and records of its own, so no line runs
   from `api/model` to it.

## Why a library exists at all

A service's contract has two ends: the code that calls it and the code that implements it. Written twice, the
two ends drift — a field is renamed on one side, a `String` becomes an `Instant` on the other, and the
compiler has nothing to say about it until something fails in production. With a library the contract is
written once: `AuthResource implements AuthController`, `AccountResource implements AccountController`, and a
change to a record breaks the build on both sides at the same time. The compiler is the integration test that
never gets skipped.

## What belongs in one

A library module contains:

- **a `@FeignClient` interface**, the `XController`, which the service implements (`api/deployment` holds two, `DeploymentController` and `CatalogController`, and deployment-service implements both);
- **the `In`/`Out` records** that interface exchanges — Lombok `@Builder` records, so the wire shape and the
  constructor are the same declaration;
- **shared value types the services compute with.** `Role`, `Status` and `Tier` in `api/organization` are closed
  enums over the words the column holds. organization-service, auth-service and deployment-service ask a `Role` what a member may
  do, and organization-, auth-, batch-, deployment- and model-service read a status through `Status`. Only
  organization-service reads a tier through `Tier`; batch-service, usage-service and inference-service keep
  their own set of the three tier words. `Price` is the other kind:
  billing-service bills a window with `Price.cost`, and usage-service explains that same charge to the customer
  with it, so the record and its rounding live in `api/billing` rather than in either service. `Overshoot`, in
  the same library, computes the quoted overshoot bound from the services' own timings.

It contains no entity, no repository, no `@Service` and no `@SpringBootApplication`. Its dependencies are
`spring-cloud-starter-openfeign` and Lombok, and nothing else.

| Library | Interface | Records |
|---|---|---|
| `api/account` | `AccountController` | `AccountIn`, `AccountOut`, `AccountExportOut` (with `Membership`, `Acceptance` and `PersonalToken`), `TokenIn`, `VerificationResendIn`, `PasswordResetIn`, `PasswordResetConfirmIn`, `AccountNameIn`, `EmailChangeIn`, `ProvisionIn`, `AccountLookupIn`, `AccountIdsIn`, `AccountRefOut` |
| `api/auth` | `AuthController` | `RegisterIn`, `LoginIn`, `TokenOut`, `ApiKeyIn`, `ApiKeyCreatedOut`, `ApiKeyOut`, `ApiKeyPrincipalOut`, `PersonalTokenIn`, `PersonalTokenCreatedOut`, `PersonalTokenOut`, `PersonalTokenExchangeIn`, `PersonalTokenExchangeOut` |
| `api/organization` | `OrganizationController` | `OrganizationIn`, `OrganizationOut`, `MemberIn`, `MemberOut`, `MemberDetailOut`, `RoleIn`, `AdminIn`, `TenantOut`; the enums `Role`, `Status`, `Tier` |
| `api/model` | `ModelController` | `ModelIn`, `ModelOut`, `ModelPage`, `ModelLive`, `ModelSpec` (with `ReplicaSpec`, `ReasoningSpec`, `LimitsSpec`, `PrefillSpec`) |
| `api/deployment` | `DeploymentController`, `CatalogController` | `DeploymentOut`, `LoadedModelOut`, `MachineOut`, `LaunchIn`, `OfferOut`, `EventOut`, `SpecOut`; of the catalog `CatalogModelOut`, `CatalogModelPageOut`, `CatalogOfferOut`, `CatalogOffersOut`, `CatalogSourceOut`, `FitOut` |
| `api/usage` | `UsageController` | `UsageEventIn`, `RefusalRecordIn`, `UsageWindowOut`, `UsageTotalOut`, `UsageSummaryOut`, `RequestPageOut`, `RequestRowOut`, `WindowOut` and the records inside it (`WindowTotalsOut`, `WindowBucketOut`, `PercentilesOut`, `StageOut`, `ThroughputOut`, `RefusedOut`) |
| `api/billing` | `BillingController` | `GrantIn`, `AdjustmentIn`, `MachineHourIn`, `BalanceOut`, `LedgerPageOut`, `LedgerRowOut`, `Price`, `Overshoot` |

The split between public and internal is visible in the interfaces themselves. `AuthController` carries both
`POST /auth/login`, which the gateway routes, and `GET /api-keys/{hash}`, which no route reaches and the gateway
calls itself;
`AccountController` carries `POST /accounts`, which auth-service calls, and `POST /accounts/verify-email`
with its `/resend`, which the gateway routes. The library does not mark which is which — the gateway's route table does, and
[Gateway](gateway.md) lists it.

## The `url` convention

Every interface declares its target the same way:

```java
@FeignClient(name = "organization", url = "${carmona.organization.url:http://organization:8080}")
```

Two things are happening in that one string. The default, `http://organization:8080`, is what the compose
network resolves — the service name is the hostname. The property placeholder, `carmona.organization.url`, is
what a test sets to point the same client at a stub, so an integration test can exercise account-service's
erasure without a real organization-service behind it. The source comments say exactly this: *"url is a
placeholder so tests can point the client at a stub; compose resolves the default."*

The same trick appears outside the libraries, which is why it is worth knowing. `GatewayApplication` builds its
`WebClient` with `baseUrl("http://auth:8080")`, and its JWT decoder takes
`@Value("${carmona.jwt.jwks-uri:http://auth:8080/auth/jwks}")` so the gateway's integration test can point it
at a JWKS stub.

The wire details that Feign makes awkward are decided once, here, rather than in each caller:

- **Cookies travel as a header.** Spring has no Feign equivalent of `@CookieValue`, so `AuthController.refresh`
  and `logout` take `@RequestHeader("Cookie") String`.
- **Instants travel in the body, not as query parameters.** `ApiKeyIn.expiresAt` is an `Instant` in the JSON
  body, and the comment explains why: `@DateTimeFormat` on an `Instant` breaks the Feign side.
  `UsageController.nextWindow(@RequestParam Instant after)` is the other case — an ISO-8601 instant in the
  query string with no `@DateTimeFormat` at all, because its formatter fails on an `Instant`, which has no
  zone.

## The services with no library

`inference-service` and `batch-service` have none. The traffic they were built for needs no Java type:

- **inference-service** is spoken to in HTTP by the gateway, which is a proxy and not a Feign client, and by
  batch-service, which posts the customer's own JSON. Neither needs a Java type for it: the body is the
  contract, and it is OpenAI's.
- **batch-service** uses the JDK's `java.net.http.HttpClient`, not Feign: `BatchWorker` posts the line's body
  to `carmona.batch.inference-url` + `/v1/chat/completions` with the `batch-line` header the gateway would
  otherwise strip. A shared interface would only get in the way of passing a body through untouched.
- **mcp-service** calls the gateway over plain HTTP and passes the JSON on, and no Java code has a client of it: the gateway proxies `/mcp` to it.
- **gateway-service** is in the same position from the other side. It calls auth-service's internal
  `GET /api-keys/{hash}` over plain HTTP, with its own `WebClient`, because a gateway filter
  has nothing to gain from a typed client.

**One internal path of each has a Java caller.** During a [change of model](deployment.md#the-change-of-model)
deployment-service calls `PUT` and `DELETE /internal/batch-holds` of batch-service and `GET /internal/in-flight` of
inference-service, with a Feign client for each (`BatchHoldClient`, `InFlightClient`) and records of its own.
There is still no library: it is the only caller of both, and a library for each would be two new repositories.
The price is that the compiler does not check those records against the two servers.

The rule that falls out: a library is written where a Java caller and a Java implementation share a contract,
and one route with one caller has not been worth a repository. Seven services, seven libraries. `api/model` is the loosest fit: its one production caller is deployment-service, and the tests of model-service
build a Feign client from the interface so that a drift between `ModelResource` and `ModelController` fails the build.
inference-service, the reader of the list, does not use it: it reads the registry with a `WebClient` and records of its own
(`RegisteredModel`), as it reads usage-service's contract with its own `UsageEvent`. The pair follows the shape of the others, so that
the contract is written once and the compiler checks the implementer against it ([Model](model.md)).

## What a change costs

Each library is its own Git repository, pinned by commit in `back`'s `.gitmodules`. So adding one field to one
record is a sequence, not a single commit: change the record in the library's repository and merge it there,
update the submodule pointer in `back`, then rebuild the implementing service and every caller, which now
either compiles or does not.

That last step is where the arrangement pays for itself. CI runs `mvn -B verify` at the root, and the
aggregator `pom.xml` lists all eighteen modules so the reactor builds them in dependency order: `api/account`
before `api/auth`, `api/organization` before the seven services that call it. A contract change that breaks a
caller fails the build rather than a request.

The cost is real and worth stating plainly: a change to a record that five services use is a change in six
repositories, and the libraries are not versioned — every module carries version `1.0.0` and the reactor builds
them together, so there is no released-version negotiation to fall back on.

## Why it is like this

**The contract lives in the middle, not in the service.** A library owned by the implementing service would
tempt the implementer to change it unilaterally. A separate repository makes a contract change a visible event
in its own history.

**Records, not entities.** No `Out` record in any of the seven libraries has a password field, a token hash or a
secret — `AccountOut` is `(id, name, email)`, `ApiKeyOut` carries a four-character `hint` and never the key
itself, and `TenantOut` is `(id, status, tier)` with no name, and `ModelOut` never has the engine key (only the entries of the list that inference-service reads do). The wire shape is a deliberate subset of the
table, and writing it down in a library is what keeps it a subset.

**One shape, two implementations, deliberately.** The gateway's `ApiKeyFormat` mirrors auth-service's `ApiKeys`
— prefix, 43 base62 characters, a 6-character CRC32 — and both files say "change both together". The gateway
cannot depend on auth-service's jar and must validate a key with no I/O, so the shape is written twice, and
`docker/check-copies.sh` (run by CI) fails
when the two copies of `checksum` and `sha256`, or the prefix and alphabet literals, stop being equal; the vector
tests `ApiKeysTest` and `ApiKeyFormatTest` pin the behaviour.

## What would change it

- **The key format is duplicated between `ApiKeys` and `ApiKeyFormat`.** Moving it into an eighth library would
  remove the duplication and give the gateway a dependency on a module whose only other purpose is to be
  implemented by a service it must not call synchronously.
- **The libraries are unversioned and built from one reactor.** Eighteen modules in one build means a contract
  change rebuilds everything, which is safe and slow. Publishing them as versioned artifacts would make the
  upgrade explicit per consumer, at the cost of tracking which service is on which version.
- **`url` placeholders are per-service configuration.** A service registry or discovery would replace them, and
  would also take away the property a test uses to point a client at a stub.
- **A change still spans repositories.** One Git repository per module is a project decision, and its cost
  lands squarely on the contracts: the more services share a record, the more submodule pointers move together.

## Where to look

- [AuthController.java](https://github.com/carmonaai/back/blob/main/api/auth/src/main/java/ai/carmona/auth/AuthController.java) — the largest contract, public and internal.
- [OrganizationController.java](https://github.com/carmonaai/back/blob/main/api/organization/src/main/java/ai/carmona/organization/OrganizationController.java) — the seven-consumer contract, in full.
- [Price.java](https://github.com/carmonaai/back/blob/main/api/billing/src/main/java/ai/carmona/billing/Price.java) — the one type both sides of the money compute with.
- [organization/pom.xml](https://github.com/carmonaai/back/blob/main/api/organization/pom.xml) — everything a library module is allowed to depend on.
- [pom.xml](https://github.com/carmonaai/back/blob/main/pom.xml) — the eighteen modules the reactor builds in order.
