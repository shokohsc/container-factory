FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /cfctl ./cmd/cfctl/

FROM gcr.io/distroless/static-debian12
COPY --from=builder /cfctl /cfctl
ENTRYPOINT ["/cfctl"]
