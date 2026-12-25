# Which replicas may take work

How inference-service picks the engine replica for a request: which replicas are eligible, what the operator can do to
them, and what is not looked at. This page explains the choice; the keys are in the
[configuration of inference-service](../operations/configuration-inference.md) and, for a model's own `replicas`, the
[model entry reference](../services/inference-configuration.md).

Before a request reaches an engine, one choice is made: which replica of the model gets it. The way back, once an engine answers, is on [How a token finds its client](routing.md). A model has a list of engine replicas (a registered model has at most 16), not one URL, and each has
its own `slots` and `queue` ([Add a model](../services/inference-add-a-model.md)).

1. **The gates say which replicas are eligible.** `GateChain` asks every gate about every replica and keeps a
   replica only if all of them say yes. A gate that throws is treated as open, so a bug in a gate does not take
   a model down. The two gates are the health gate and the operator's drain.
2. **If no replica is eligible the request is refused at once** with 503 `engine_unavailable`. It does not wait
   for a slot, because a wait would not help: only a 429 is waited for.
3. **The health gate** (`ReplicaHealth`) lives in memory and is off by default. It is on in
   `docker/compose.fleet.yaml`. A replica is taken out after 3 failed scrapes of its `/metrics` (every 5 s) or 3
   connect failures within 10 s, and let back after 2 good scrapes.
4. **The drain gate** (`ReplicaDrain`) holds the state an operator set: `READY`, `DRAINING` or `OFF`. A
   draining or off replica takes no new request, and the requests it holds are left to finish. The states live in
   Valkey, in the hash `v1:replica:{model}:state` (field = replica index, value `STATE|since|until|reason`, no
   expiry), and each service replica refreshes its snapshot of it every second.
5. **Among the eligible replicas the request takes a slot on the better of two random ones**, by the used fraction
   of the replica's KV token budget. If neither of the two has room, any other with room is tried. The slot is a
   lease in Valkey ([admission](../requests/admission.md); [why leases](../decisions/0001-slot-leases-in-shared-store.md)).

The operator changes the state on the management port, 8081: `GET /actuator/drain` lists the replicas and
`POST /actuator/drain` takes `{model, replica, state, grace, until}`. It answers 400 for a bad body, 404
(`unknown_model`, `unknown_replica`), 409 `already_draining` when a drain is already running and 503
`state_unavailable` when Valkey does not answer. The endpoint has no login: the port must stay unpublished.

The 503 `engine_unavailable` of a chat request, the one in step 2, carries a 5 s `Retry-After`: `ApiErrorHandler`
sets it on every 503 of the service but `model_switching`, and replaces whatever the gate computed from the replicas' own back-off.

The alerts for this page (`ReplicaUnhealthy`, `ReplicaWentUnhealthy`, `ReplicaDrainOverdue`) are in
[Alerts](../operations/alerts.md#the-engine-replicas).

## What would change it

| Ceiling | Would change if |
|---|---|
| Replica choice is the better of two random replicas by KV budget; it does not look at queue depth or at the prefix a replica holds | measurements show an unbalanced fleet |
| No prefix-aware routing | a prefix cache worth steering traffic towards across replicas, which is a router concern rather than Java |

## Where to look

- [Admission](../requests/admission.md) — the slot lease taken on the chosen replica.
- [Routing](routing.md) — the way back, from the engine to the one client.
- [`GateChain.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/GateChain.java) — the gates and how they combine.
