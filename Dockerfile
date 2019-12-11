FROM golang:alpine3.10
RUN mkdir /app
COPY . /app
WORKDIR /app
# install gcc and other dependencies
# gcc is required by sqlite database that is required to run this app
RUN set -ex && apk add --no-cache gcc musl-dev
RUN apk update && apk add --no-cache ca-certificates
# download deps and build app
RUN go get ./...
RUN go build -o dr-discovery-service cmd/dr-discovery-service/main.go
EXPOSE 7060
ENTRYPOINT [ "/app/dr-discovery-service", "-prod"]