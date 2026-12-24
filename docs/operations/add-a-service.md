# Add a service

This is the list of what to touch when a new service joins the stack, in the order that works. A service is two Git
repositories: a contract library `<name>` and the application `<name>-service`
([what each one holds](../services/libraries.md)). The example is `deployment`, added in one pass: the modules, the
compose service, the Prometheus job, the copies checks and one smoke read.

Each step ends on a check you can run. Commands run from the root of the superproject unless the step says otherwise.

## 1. The two repositories

1. Create `<name>` and `<name>-service` in the GitHub organization and add them as submodules at `api/<name>` and
   `api/<name>-service` (the URLs in `.gitmodules` have the form `https://github.com/carmonaai/<name>.git`).
2. Let the CI token read both. When the clone fails, CI loops over every URL in `.gitmodules` and stops naming the first
   repository the token cannot read, so the list is not edited in the repository. The change is on the token's own settings, and it
   needs read access to Contents ([the token for the modules](ci.md#the-token-for-the-modules)).
3. Add both modules to the root `pom.xml`. The file builds in dependency order, so the library goes before its
   service, and a service goes after every library it calls (`deployment-service` is listed after `model` and
   `organization`, which it calls).

Done when: `mvn -q verify -pl api/<name>-service -am` passes.

## 2. The library

- Copy the pom of an existing library and set the `artifactId`. A library depends on `spring-cloud-starter-openfeign`
  and `lombok`, with `spring-boot-starter-test` for tests, and on nothing else.
- Write one `XController` Feign interface and the `In` and `Out` records it takes and returns, in the package `ai.carmona.<name>`.
  A record that no caller of the library uses can stay in the service: `deployment` keeps `DeploymentIn` and `EngineIn` in
  deployment-service, and its library holds only `Out` records.
- Declare the client with a URL placeholder, so a test can point it at a stub and compose resolves the default:

```java
@FeignClient(name = "<name>", url = "${carmona.<name>.url:http://<name>:8080}")
```

The service name is the host name, so the compose service in step 6 must be called `<name>`.

## 3. The service

- Copy the pom of an existing service. It needs the web starter (`spring-boot-starter-webmvc` in Spring Boot 4), JPA,
  Flyway with `flyway-database-postgresql`, the actuator, `micrometer-registry-prometheus`, the circuit breaker
  starter and `resilience4j-bulkhead`, the library, and for tests the Testcontainers PostgreSQL module and the
  Failsafe plugin.
- Set `lombok.version` to the one the other poms set, and `java.version` to 25.
- Write `XApplication`, `XResource` (implements the library's interface), `XService`, `XRepository` and the model.
- Write `application.yaml` from an existing service. The lines that matter:
    - `spring.application.name` is the service name, `server.port` is 8080;
    - the datasource reads `DATABASE_HOST`, `DATABASE_PORT`, `DATABASE_DB`, `DATABASE_USERNAME` and
      `DATABASE_PASSWORD`, with `statement_timeout=5000` in its URL options so a stuck statement cannot hold a
      connection;
    - `spring.flyway.schemas` and `spring.jpa.properties.hibernate.default_schema` name the schema this service owns
      (`deployments`), and `ddl-auto` is `validate`;
    - `management.server.port` is 8081 and exposes `health` and `prometheus`. This port is never published and never
      routed;
    - one Feign `connect-timeout` and `read-timeout` per callee, and the circuit breaker ignoring
      `feign.FeignException$FeignClientException`, so a 4xx answer does not open it.
- Put the Dockerfile of an existing service in the module as it is. It packages a jar that is already built, so build
  with Maven first.
- Write the first migration in `src/main/resources/db/migration`, named `V<date>.<counter>__<what>.sql`
  (`V2026.11.15.001__create_tables.sql`).

If the service calls another one, list the callee's library package in `@EnableFeignClients(basePackageClasses = ...)`
and not its own. The library's interface is a Feign client too, and scanning your own package adds a client of the
service to itself.

Done when: the build passes and the readiness probe on port 8081 reports `UP` inside the container.

## 4. Tests

- Plain JUnit for logic with branches.
- One `*IT` class per service with a database, run by Failsafe in `mvn verify` and not in `mvn package`. It starts a
  PostgreSQL Testcontainer with the same image digest as `compose.yaml`, feeds the `DATABASE_*` names with
  `@DynamicPropertySource` and calls the service through the library's own interface:

```java
new FeignClientBuilder(context).forType(XController.class, "x-it").url("http://localhost:" + port).build()
```

That call is the check that the Resource and the Feign contract agree. A service that calls another one stubs the
callee with the JDK's `com.sun.net.httpserver.HttpServer` and sets the placeholder from step 2 to its address.

## 5. The internal secret and the copies

Skip this step if the service guards no endpoint and calls none that is guarded.

- Copy `InternalToken.java`, `InternalTokenTest.java` and `TestInternalToken.java` from another service. Change only the
  imports and the `CALLEES` set (the Feign clients of this service that call a guarded endpoint).
- `docker/check-copies.sh` finds the copies with the pattern `api/*-service/.../InternalToken.java`, so the new one is
  compared at once. If the files differ in any other way, the script fails.
- The same script lists, word by word, the files allowed to spell some names: `"id-account"` (the gateway and the
  library controllers that read it), `"id-organization"`, `"org-"` and others. A new reader of one of them fails
  until its file is added to that line. Where you add a new fixed name, add a line to
  `docker/check-copies-guards.sh` that breaks it, so the script proves its own check can fail.
- In `compose.yaml` give the service `secrets: [internal_token]`. `docker/init-secrets.sh` makes the file. The service
  refuses to start without it, and nothing turns the check off.

Done when: `bash docker/check-copies.sh` and `bash docker/check-copies-guards.sh` pass.

## 6. Compose

Add the service to `docker/compose.yaml` next to the others:

```yaml
  <name>:
    secrets: [internal_token]
    build: ../api/<name>-service
    environment: *database
    depends_on:
      db: { condition: service_healthy }
      # every callee the service needs at start
    healthcheck: *readiness
    networks: [internal]
```

There is no `ports`: only the gateway publishes a port. The service name is the host name every Feign client uses, and
the readiness anchor probes the actuator with bash's `/dev/tcp`, because the JRE image has no curl.

## 7. The gateway route

The route lives in the `gateway-service` repository, so this is a commit there and a new pointer here. Add an entry to
the routes in its `application.yaml`:

- `id`, `uri: http://<name>:8080`;
- a `Path` predicate listing the paths one by one, and `Method`. Do not use `/**`: expose only what a customer reads.
  The operator's calls of `deployment-service` have no route at all;
- `metadata` with `connect-timeout: 1000` and a `response-timeout`.

Timeouts nest: the route's `response-timeout` must exceed the worst case of the service behind it, retries included.
Most routes are 15000 ms (the default floor), and the window read of usage-service has 30000 because it runs several statements in turn.

Done when: a request through the gateway reaches the service and the management port does not.

## 8. Metrics

Three edits, and the third is the one that is forgotten:

1. In `docker/prometheus/prometheus.yml` add a job named like the service. One replica is a static target
   (`targets: ["<name>:8081"]`). A service with several replicas uses `dns_sd_configs`, and
   `docker/check-prometheus.sh` checks this for a fixed list of jobs only (`inference`, `gateway`, `engine`, `vllm`): add the new job to the `for j in` loop, or a static target passes unnoticed.
2. In `docker/prometheus/rules.yml` add the name to the `job=~` regex of `ServiceDown`. Without it
   `up{job="<name>"} == 0` matches no rule, and a dead service is silent.
3. In `docker/prometheus/rules.test.yml` add a case like "ServiceDown names deployment-service when it stops answering",
   and run `bash docker/check-prometheus.sh`.

The words "eleven services" in the comments and the [Alerts](alerts.md) page change with the count.

## 9. The smoke test

In `docker/smoke.sh` add the happy path of each new route through the gateway, and its 401, 403 and 404 cases.
`deployment` added a `GET` of the organization's deployments expecting 200 (the route read, one line), and later a section of its own
("Deployments"), which makes a deployment and reads it back. A read that is private to a member also goes into the list of reads
that answer a stranger with a 404.

## 10. The docs

Add a page under `docs/services/` and a row in the `nav` of `mkdocs.yml`. Update the counts in `services/index.md`
and `services/libraries.md` (services, libraries and repositories).

## Before you push

Run `mvn verify` from the root, then `check-copies.sh`, `check-copies-guards.sh`, `check-prometheus.sh` and
`check-dashboards.sh` from `docker/`, then `docker compose up -d --build --wait` and `bash smoke.sh` there. The stack
needs three things first: `docker/.env`, the internal secret file from `bash init-secrets.sh`, and the simulated engine
image (compose aborts without the first two; the image is a local build, `bash docker/sim/build.sh`). [Run it on your machine](../start/run-locally.md)
explains all three, step by step, and [CI](ci.md) runs the same. If a step fails, look in [Troubleshooting](troubleshooting.md); the files
of `docker/` are listed in [Scripts, compose files and ports](scripts.md); the settings of the new service go into the
[configuration reference](configuration.md). CI does the
same, and a broken migration, a Resource and Feign mismatch or a changed copy fails it.

## Pitfalls already hit

- **Stale library jars.** `mvn -pl api/<service> verify` resolves the libraries from the local Maven repository. Add
  `-am` to build them in the same run, and after changing `java.version` build with `mvn clean install -DskipTests`.
  The symptom is `Failed to read candidate component class` at startup.
- **Spring Boot 4 names.** The web starter is `spring-boot-starter-webmvc`, and the HTTP clients are split out: the
  auto-configured `WebClient.Builder` needs `spring-boot-starter-webclient`. Jackson is version 3 (`tools.jackson`).
- **No bulkhead without the dependency.** The circuit breaker starter lacks `resilience4j-bulkhead`, so no bulkhead runs
  until you add it. Set `disable-time-limiter`, `disable-thread-pool` and `enable-semaphore-default-bulkhead` to true in
  `spring.cloud.circuitbreaker.resilience4j`. With the thread pool on, a downstream 4xx arrives wrapped in an
  `ExecutionException`.
- **Instants on a shared Feign interface.** Do not put `@DateTimeFormat` on an `Instant` parameter: Feign formats
  through it and fails with `UnsupportedTemporalTypeException`. A plain `Instant` round-trips as ISO-8601.
- **Something taken per request and given back** (a permit, a slot) in WebFlux code: use `usingWhen(acquire, use,
  release)`. A `doFinally` on the body never runs when the client leaves before the body is subscribed.
- **A command in a shell script that pipes into `grep -q` or `head -1`** while it keeps writing dies on the broken pipe
  under `set -o pipefail`. Capture the output in a variable first.
- **Git Bash on Windows** rewrites container paths such as `/tmp/x` in `docker compose exec`. Prefix that one call with
  `MSYS_NO_PATHCONV=1`, not the whole script.
