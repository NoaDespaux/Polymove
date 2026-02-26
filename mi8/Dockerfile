FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go build -o /mi8

FROM alpine:3.19
WORKDIR /app
COPY --from=build /mi8 /usr/local/bin/mi8
EXPOSE 50051
ENTRYPOINT ["/usr/local/bin/mi8"]
