# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /src

# Download deps first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/simono .

# distroless/static includes CA certificates (needed for HTTPS calls to Slack)
# and a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/simono /simono
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/simono"]
# Pass flags at run time, e.g.: docker run simono -mode=http -signing-secret=...
