FROM golang:1.21-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/gitagentic-node ./node && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/ga ./cli

FROM alpine:3.19
RUN apk add --no-cache ca-certificates && \
    addgroup -S gitagentic && adduser -S -G gitagentic gitagentic
WORKDIR /home/gitagentic
COPY --from=builder /out/gitagentic-node /usr/local/bin/
COPY --from=builder /out/ga /usr/local/bin/
USER gitagentic
EXPOSE 9000 8080
ENTRYPOINT ["gitagentic-node"]
CMD ["--port", "9000", "--bootstrap", "node.gitagentic.dev"]
