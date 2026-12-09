# Build context: repository root.
FROM golang:1.27-alpine AS build
# The API imports the shared price engine through a local replace (../posengine).
WORKDIR /src/api
COPY apps/posengine/ /src/posengine/
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ ./
# timetzdata embeds the zone database so branch timezones work in a minimal image.
RUN CGO_ENABLED=0 go build -trimpath -tags timetzdata -ldflags="-s -w" -o /out/pos-api ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/pos-api /pos-api
EXPOSE 8080
ENTRYPOINT ["/pos-api"]
