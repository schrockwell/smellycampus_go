# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -trimpath \
    -o /out/smellycampus \
    ./cmd/smellycampus

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/smellycampus /smellycampus

ENV PORT=4567
EXPOSE 4567

USER nonroot:nonroot

ENTRYPOINT ["/smellycampus"]
