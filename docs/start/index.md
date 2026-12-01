# Start here

**Two tutorials that take you from a clone of the repository to your own request answered by the stack.**

Do them in this order. The first one gives you a running stack and a passing smoke test. The second sends a
chat request through the gateway, streams one, and finds the request in the usage numbers.

| Tutorial | You end with | You need |
|---|---|---|
| [Run the stack](run-locally.md) | the whole stack running on your computer and `smoke.sh` passed | Git, Docker with Compose v2, JDK 25, Maven, a Bash shell |
| [Make your first call](first-call.md) | a chat completion, a streamed one, and the request in the usage numbers | the stack from the first tutorial, and `curl` |

On the default stack the model engine is a simulator, so no GPU is needed. A real model on a GPU is a later step,
described in [Beyond the first run](../operations/running.md).

## After the tutorials

- To call the API from your own code, the routes are in the [API overview](../api/index.md) and its reference pages.
- To see what the request you just sent went through, read [The path of a request](../requests/index.md).
- If a step failed, [Troubleshooting](../operations/troubleshooting.md) lists the failures that were seen and their causes.
