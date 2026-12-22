# Etapa de compilación.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/api ./cmd/seed

# Imagen final: solo los binarios, sin usuario root.
FROM alpine:3
RUN adduser -D -H nidos
COPY --from=build /out/ /usr/local/bin/
USER nidos
EXPOSE 8080
ENTRYPOINT ["api"]
