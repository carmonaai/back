# The machine agent (PLAN 3.6): one static binary in a scratch image.
#   docker build machine-agent                      the runtime image
#   docker build --target test machine-agent        gofmt, go vet and the Go tests with the race detector
#
# builder: the same pinned Go image as docker/sim/Dockerfile (by digest). No dependencies, so there is no module download.
FROM golang:1.26.6@sha256:0d1d3a794be25f809dd2cb3160d8c73276c4056a9f8242a138e908ddeee7b6b6 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/machine-agent .

# test: gofmt over every file, go vet and all of the module's tests. -race needs cgo, which this image has (gcc); the binary above is built without it.
FROM builder AS test
RUN files="$(gofmt -l .)"; [ -z "$files" ] || { printf 'not formatted (gofmt):\n%s\n' "$files"; exit 1; }
RUN go vet ./... && go test -race -count=1 ./...

# runtime: the binary and the CA bundle. A numeric non-root user and no shell. The agent speaks to a unix socket, to its own
# port, and over HTTPS to the model hub, so the bundle of the builder image is copied in: without it every download
# fails to verify the hub's certificate. The user needs the host's docker group to open the socket (--group-add).
FROM scratch
COPY --from=builder /out/machine-agent /machine-agent
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
USER 65532:65532
ENTRYPOINT ["/machine-agent"]
