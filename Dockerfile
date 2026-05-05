# -- Build frontend --
FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm install
COPY frontend/ .
RUN npm run build

# -- Build Go binary --
FROM golang:1.26-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY --from=frontend /app/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 go build -o camble-shortener .

# -- Final image --
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend /app/camble-shortener .

EXPOSE 8080
ENV PORT=8080
ENV DB_PATH=/data/camble.db
VOLUME ["/data"]

ENTRYPOINT ["./camble-shortener"]
