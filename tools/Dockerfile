FROM --platform=$BUILDPLATFORM golang:1.22-alpine AS builder
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /cfctl ./cmd/cfctl/

FROM --platform=$TARGETPLATFORM gcr.io/distroless/static-debian12
COPY --from=builder /cfctl /cfctl
ENTRYPOINT ["/cfctl"]
