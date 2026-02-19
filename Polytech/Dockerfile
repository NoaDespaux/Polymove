FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /polytech

FROM alpine:3.19
WORKDIR /app
COPY --from=build /polytech /usr/local/bin/polytech
EXPOSE 8084
ENTRYPOINT ["/usr/local/bin/polytech"]
