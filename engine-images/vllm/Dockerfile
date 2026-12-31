# The official vLLM image plus the bitsandbytes add-on: without it vLLM refuses a pre-quantised bitsandbytes copy ("Unknown
# quantization method"). The base is pinned by digest, the two wheels by sha256, and --no-deps leaves the base's own packages
# as they are. vLLM finds the add-on by its entry point and loads it in every start, so there is no ENV and no entry point here.
# `python3 -m pip` installs into the Python that holds vLLM. Keep the base the same image as `carmona.deployment.engine.image`:
# a machine that holds that one then fetches only what is added here.
FROM vllm/vllm-openai:v0.35.0@sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56

COPY requirements.txt NOTICE /opt/carmona/
RUN python3 -m pip install --no-cache-dir --no-deps --require-hashes -r /opt/carmona/requirements.txt
