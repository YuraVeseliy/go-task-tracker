FROM golang:1.25-bookworm AS build
WORKDIR /src/academic
COPY --from=shared go.mod go.sum /src/internal/
COPY go.mod go.sum ./
RUN go mod download
COPY --from=shared . /src/internal/
COPY . .
ARG COVERAGE_FLAGS
RUN CGO_ENABLED=0 GOFLAGS="$COVERAGE_FLAGS" go build -mod=readonly -trimpath -o /out/service ./cmd/app \
    && cp ./config.docker.yaml /out/config.yaml

FROM debian:bookworm-slim
COPY --from=build /out/service /usr/local/bin/service
COPY --from=build /out/config.yaml /etc/task-tracker/config.yaml
ENV configPath=/etc/task-tracker/config.yaml
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/service"]
