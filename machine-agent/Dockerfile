# The machine agent (PLAN 3.6): one static binary in a scratch image.
#   docker build machine-agent                      the runtime image
#   docker build --target test machine-agent        go vet and the Go tests with the race detector
#
# builder: the same pinned Go image as docker/sim/Dockerfile (by digest). No dependencies, so there is no module download.
FROM golang:1.26.6@sha256:0d1d3a794be25f809dd2cb3160d8c73276c4056a9f8242a138e908ddeee7b6b6 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/machine-agent .

# test: all of the module's tests. -race needs cgo, which this image has (gcc); the binary above is built without it.
FROM builder AS test
RUN go vet ./... && go test -race -count=1 ./...

# runtime: nothing but the binary. A numeric non-root user and no shell. The agent speaks to a unix socket and to its own
# port only, so there is no CA bundle either. The user needs the host's docker group to open the socket (--group-add).
FROM scratch
COPY --from=builder /out/machine-agent /machine-agent
USER 65532:65532
ENTRYPOINT ["/machine-agent"]
