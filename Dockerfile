FROM node:20-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.22-alpine AS backend-builder
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/mark

FROM alpine:3.19
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app
COPY --from=backend-builder /app/mark /app/mark
COPY --from=frontend-builder /app/frontend/dist /app/static
RUN chown -R app:app /app
USER app
ENV MARK_ADDR=:8080
ENV MARK_FILES_DIR=/data
ENV MARK_STATIC_DIR=/app/static
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/app/mark"]
