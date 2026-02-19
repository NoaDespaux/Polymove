FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /erasmumu

FROM alpine:3.19
WORKDIR /app
COPY --from=build /erasmumu /usr/local/bin/erasmumu
EXPOSE 8085
ENTRYPOINT ["/usr/local/bin/erasmumu"]
