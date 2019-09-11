# Build Instructions

## To build
go build bitbucket.org/project-alkemi/dr-discovery-service/cmd/dr-discovery-service

## To Run
go run bitbucket.org/project-alkemi/dr-discovery-service/cmd/dr-discovery-service

## To Test
go test bitbucket.org/project-alkemi/dr-discovery-service/cmd/dr-discovery-service

## To Clean
go clean bitbucket.org/project-alkemi/dr-discovery-service/cmd/dr-discovery-service

## To Generate Documentation
swag init -g cmd/dr-discovery-service/main.go --output docs/swagger/
