# Production Container Specification for telco-subscriber-rating-engine-go-fiber-v2026-p50
FROM alpine:3.19
RUN apk add --no-cache bash curl
WORKDIR /app
COPY . /app
EXPOSE 8080
CMD ["echo", "telco-subscriber-rating-engine-go-fiber-v2026-p50 container environment ready."]
