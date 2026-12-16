# The basalt engine (https://github.com/jesdga95/basalt, MIT), built from its release archive, for the machines that rent a GPU.
# It holds no model and no secret: the agent downloads the model into a volume and passes the key in the environment, and
# entrypoint.py turns both into a basalt command line. Everything that can change is pinned here: the base image by digest,
# the archive by sha256, uv by version, and every Python wheel by uv.lock inside the archive.
FROM nvidia/cuda:13.0.2-runtime-ubuntu24.04@sha256:6a0e31b59e70890446f2c17356d6efc0d54260090a8c63d6ca7c2ad049db95d2

ARG BASALT_URL=https://github.com/jesdga95/basalt/releases/download/v0.8.0/basalt-v0.8.0-linux-x64.tar.gz
ARG BASALT_SHA256=f398fc998b1d54136c400684607c6e0ee2bb2c4169f179c700976c7da0da85bd
ARG UV_VERSION=0.12.19

# One layer, so the archive, uv, curl and the apt lists never stay in the image. `sha256sum -c` fails the build on a changed
# archive. The archive has one top folder, hence --strip-components=1. `uv sync` reads PyPI: that is why the image is built once, in CI.
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3 python3-venv ca-certificates curl \
        libavcodec60 libavformat60 libavutil58 libswscale7; \
    curl -fsSL -o /tmp/basalt.tar.gz "$BASALT_URL"; \
    echo "$BASALT_SHA256  /tmp/basalt.tar.gz" | sha256sum -c -; \
    mkdir /opt/basalt; \
    tar -xzf /tmp/basalt.tar.gz -C /opt/basalt --strip-components=1; \
    python3 -m venv /opt/uv; \
    /opt/uv/bin/pip install --no-cache-dir "uv==$UV_VERSION"; \
    cd /opt/basalt; \
    UV_PYTHON_DOWNLOADS=never /opt/uv/bin/uv sync --locked --no-dev --no-cache --python /usr/bin/python3; \
    rm -rf /opt/uv /tmp/basalt.tar.gz; \
    apt-get purge -y --auto-remove curl; \
    rm -rf /var/lib/apt/lists/*

# The build fails here, loudly, if the archive had another layout or lost its licence files (the MIT notice must travel with the binary).
RUN test -x /opt/basalt/bin/basalt && test -d /opt/basalt/serve && test -s /opt/basalt/pyproject.toml \
    && test -x /opt/basalt/.venv/bin/python && test -s /opt/basalt/LICENSE && test -s /opt/basalt/THIRD_PARTY_LICENSES

COPY entrypoint.py NOTICE /opt/carmona/

LABEL carmona.basalt.version="v0.8.0"

# Port 8000 is the only one the agent publishes. Root, because the model cache volume belongs to root and basalt writes /dev/shm.
# No HEALTHCHECK: the agent never reads it, and the probe of the platform asks /health itself.
EXPOSE 8000
ENTRYPOINT ["python3", "/opt/carmona/entrypoint.py"]
