---
status: accepted
date: 2026-10-07
---

# In-flight capacity is shared across replicas through slot leases, not an external router

## Context and problem statement

Admission used to count requests in flight in each inference-service JVM's memory, so every added replica multiplied the caps. The caps have to hold for the whole fleet, whatever the number of inference-service replicas.

## Considered options

- **Slot leases in the shared cache store (Valkey).** Time-limited claims, taken atomically with the same Lua pattern as the rate buckets. Tier shares, fair ordering and the bounded wait stay in Java.
- **Pin each engine replica to one inference-service replica.** Counters stay exact in memory, but it needs membership and failover logic that a replica death exercises daily.
- **An external router that owns slots and flow control** (llm-d scheduler, Gateway API Inference Extension). Closer to how the large vendors do it (a router plus per-replica concurrency) and it gives cache-aware routing for free, but it needs Kubernetes and a large dependency for a small team.

## Decision outcome

Chosen: slot leases in Valkey. Any number of inference-service replicas see one count per engine replica. The code is `Leases`, with four Lua scripts (`lease-take`, `lease-renew`, `lease-release`, `lease-load`).

### Consequences

- One extra cache round trip per admitted request.
- If the cache store is down, each replica admits against its fair share (the engine's slots divided by the configured replica count) and the `LeaseStoreDown` alert fires. It does not fall back to the full per-replica caps, which would multiply capacity by the replica count, and it does not refuse traffic.
- Each lease is its own entry (unique id, expiry), not a bare counter, so a double release is harmless.
- A lease carries an expiry (`carmona.inference.lease-ttl`, 30 s as shipped; see [Configuration of inference-service](../operations/configuration-inference.md#limits-timeouts-and-leases)) and its holder renews it every third of that while the request runs. A crashed replica cannot hold slots for ever, and a request of any length keeps its slot.
- Admission is a revenue-critical path: read every change to it line by line.

## More information

- Revisit when the Kubernetes work starts, or when a second component needs slot state (an autoscaler, a router). Then look again at whether leases move behind a deeper seam or give way to an external router. Until then, lease acquire and release stay in one place in the code.
- [Admission](../requests/admission.md) shows where leases sit in a request. [Capacity and fairness](../inference/capacity.md) explains the tier shares.
- Code: [Leases.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Leases.java).
