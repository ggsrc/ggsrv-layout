# Private Go modules: pass a git config that holds the credential as a
# BuildKit secret, never as a build argument (arguments and anything written
# by RUN stay in the image layers):
#
# Use a dedicated, owner-only Git config outside the build context.
# Restrict access to exported builder caches because they include module source.
#
#   docker buildx build --secret "id=gitconfig,src=$HOME/.config/build.gitconfig" \
#     --build-arg 'GOPRIVATE=github.com/my-org/*' -f docker/Dockerfile .
#
# Without the secret the build uses public modules only.
FROM golang:{{ cookiecutter.go_version }}-alpine AS build

RUN apk add --no-cache git

# Module path patterns to fetch directly instead of through the Go proxy.
ARG GOPRIVATE=""

WORKDIR /src
RUN mkdir -p /src/api/go

# Caching layers for dependencies
COPY ./go.mod ./go.sum* ./
COPY ./api/go/go.mod ./api/go/go.sum ./api/go/
COPY ./go.work ./go.work.sum* ./

RUN go env -w GOMODCACHE=/go/pkg/mod GOCACHE=/root/.cache/go-build
# Modules go into this builder-stage layer (not a cache mount), so whenever
# the layer is reused, from a local or an imported cache, the modules come
# with it. The layer is rebuilt only when go.mod, go.sum or go.work change.
# The credential is mounted for this step only and is never in a layer.
RUN --mount=type=secret,id=gitconfig,target=/root/.gitconfig,required=false \
    GOPRIVATE="${GOPRIVATE}" go mod download

COPY . .

RUN mkdir -p /app/bin

# Every module is in the layer above, so the build never needs the network
# or a credential.
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOPROXY=off \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    go build -o /app/bin ./...

# https://github.com/GoogleContainerTools/distroless/blob/master/examples/go/Dockerfile
# Use distroless would loss us the ability to k exec into the pod
FROM gcr.io/distroless/cc-debian13
COPY --from=build /app/bin/* /

ARG GIT_SHA=unknown
ARG BUILD_TIME=unknown
ENV GIT_SHA=$GIT_SHA
ENV BUILD_TIME=$BUILD_TIME

EXPOSE 8080 9090 4014

ENTRYPOINT ["/server"]
