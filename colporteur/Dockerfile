FROM golang:1.23-alpine AS build
WORKDIR /app
COPY colporteur/go.mod colporteur/go.sum* ./colporteur/
COPY mi8/go.mod mi8/go.sum* ./mi8/
RUN cd colporteur && go mod download
COPY colporteur/ ./colporteur/
COPY mi8/ ./mi8/
RUN cd colporteur && go build -o /colporteur .

FROM alpine:3.19
COPY --from=build /colporteur /usr/local/bin/colporteur
ENTRYPOINT ["/usr/local/bin/colporteur"]
