# Glama / registry introspection image. Builds the Linux binary and serves
# MCP over stdio; desktop tools report "unsupported" off Windows, which is
# all an introspection check needs (initialize + tools/list).
FROM golang:1.27.5-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /winpod .

FROM debian:bookworm-slim
RUN useradd --create-home --uid 10001 winpod
COPY --from=build /winpod /usr/local/bin/winpod
USER winpod
ENV WINPOD_STATE_DIR=/tmp/winpod-state
ENTRYPOINT ["/usr/local/bin/winpod", "--stdio"]
