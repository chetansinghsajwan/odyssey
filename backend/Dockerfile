# The Odyssey API as a small static image. Build it from this folder: docker build -t odyssey-backend .
# The image holds only the server. Migrations run from outside, with goose (see README.md).
FROM golang:1.26 AS build
WORKDIR /src

# The module files come first, so the dependency download is cached until they change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/odyssey ./cmd/odyssey

# Receipts are files in RECEIPTS_DIR unless RECEIPTS_BUCKET is set. Mount a persistent volume there in production, or use the bucket.
RUN mkdir /out/receipts

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/odyssey /odyssey
COPY --from=build --chown=nonroot:nonroot /out/receipts /receipts
ENV RECEIPTS_DIR=/receipts
USER nonroot
EXPOSE 8080
# The host probes /healthz and /readyz itself, and this image has no shell or curl for a check.
HEALTHCHECK NONE
ENTRYPOINT ["/odyssey"]
