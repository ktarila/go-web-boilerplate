# One image: the Go binary with the React app inside. `serve` and `worker` are
# commands of it. Build with: make docker-up, or docker build .

FROM node:24-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY api /src/api
COPY frontend ./
RUN npm run build

FROM golang:1.27-alpine AS build
# go.mod says which Go. The image refuses one newer than its own without this.
ENV GOTOOLCHAIN=auto
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/frontend/dist ./frontend/dist
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /app ./cmd/app

# No shell and no package manager: only the binary, certificates and /tmp.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app /app
EXPOSE 8090
ENTRYPOINT ["/app"]
CMD ["serve"]
