FROM node:22-alpine AS ui
WORKDIR /src/web
COPY web/package*.json web/.npmrc ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/shorturl ./cmd/shorturl

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /bin/shorturl /app/shorturl
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/app/shorturl"]
