FROM golang:1.23-alpine AS build
WORKDIR /app
COPY laposte/go.mod laposte/go.sum* ./laposte/
RUN cd laposte && go mod download
COPY laposte/ ./laposte/
RUN cd laposte && go build -o /laposte .

FROM alpine:3.19
WORKDIR /app
COPY --from=build /laposte /usr/local/bin/laposte
EXPOSE 8086
ENTRYPOINT ["/usr/local/bin/laposte"]
