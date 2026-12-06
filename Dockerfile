FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /rhythmic-api ./cmd/api

FROM alpine:3.22
RUN apk add --no-cache ca-certificates ffmpeg
WORKDIR /app
COPY --from=build /rhythmic-api /app/rhythmic-api
COPY public /app/public
RUN mkdir -p /app/public/uploads/covers
EXPOSE 8090
CMD ["/app/rhythmic-api"]
