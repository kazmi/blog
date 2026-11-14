# build stage
FROM golang:1.27.3-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
  -trimpath -ldflags="-s -w" \
  -o /out/api ./cmd/api

# runtime stage
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api

USER nonroot:nonroot

ENV PORT=4000
ENV APP_ENV=production
EXPOSE 4000

ENTRYPOINT ["/api"]