FROM golang:1.23-alpine AS build
WORKDIR /app
COPY Polytech/go.mod Polytech/go.sum* ./Polytech/
COPY mi8/go.mod mi8/go.sum* ./mi8/
RUN cd Polytech && go mod download
COPY Polytech/ ./Polytech/
COPY mi8/ ./mi8/
RUN cd Polytech && go build -o /polytech .

FROM alpine:3.19
WORKDIR /app
COPY --from=build /polytech /usr/local/bin/polytech
EXPOSE 8084
ENTRYPOINT ["/usr/local/bin/polytech"]
