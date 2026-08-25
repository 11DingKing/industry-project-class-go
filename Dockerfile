FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/industry-server ./cmd/server

FROM debian:bookworm-slim
WORKDIR /app
RUN useradd --create-home --uid 10001 appuser && mkdir -p /app/data && chown -R appuser:appuser /app
COPY --from=build /out/industry-server /app/industry-server
USER appuser
ENV HTTP_ADDR=:8080 DB_PATH=/app/data/industry.db
EXPOSE 8080
ENTRYPOINT ["/app/industry-server"]
