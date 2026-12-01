---
status: accepted
date: 2026-10-11
---

# The Files and Batch API is built, and hidden in production

## Context and problem statement

The Files and Batch API (`/v1/files...`, `/v1/batches...`) is built and tested. The first offer to customers does not include it: batch and the Files API were listed with the launch's non-goals, to be revisited when customers ask for them. The question was what the running system does with the routes meanwhile.

## Considered options

- **Hide it with one setting.** The routes and batch-service stay as they are, and the gateway answers as if the URL did not exist.
- **Offer it from the first day.** Not chosen: it is a launch non-goal.

## Decision outcome

Chosen: hide it. While `carmona.gateway.batch-enabled` is `false`, every method on those paths is answered by the gateway with the 404 `not_found` of an unknown URL, before the API key is looked at. A caller with no key, a wrong key and a valid key see the same answer, so a caller cannot tell hidden from absent. The production profile sets `false`; the base settings (the test harness, CI and the local stack) keep it `true`.

### Consequences

- batch-service keeps running, so its storage path and its limits stay exercised and the smoke test keeps passing.
- Offering batch later is one setting, `carmona.gateway.batch-enabled` (see [Configuration](../operations/configuration.md#gateway-service)).
- A production gateway started without the `prod` profile leaves batch visible, and also leaves the `cmn_test_` key prefix accepted.
- Pages that describe batch describe a built feature that production does not offer. [Batch API design](../operations/batch-api.md) says so.

## More information

- Date: 2026-10-11, the day the scope of the first offer was written down. The code comments call this decision D-05.
- Code: [BatchHiddenFilter.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/BatchHiddenFilter.java) and [application-prod.yaml](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/resources/application-prod.yaml).
