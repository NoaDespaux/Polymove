FROM golang:1.23-alpine AS build
WORKDIR /app
COPY colporteur/go.mod colporteur/go.sum* ./colporteur/
RUN cd colporteur && go mod download
COPY colporteur/ ./colporteur/
RUN cd colporteur && go build -o /colporteur .

FROM alpine:3.19
COPY --from=build /colporteur /usr/local/bin/colporteur
ENTRYPOINT ["/usr/local/bin/colporteur"]
