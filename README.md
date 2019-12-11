# Data Relay Discovery Service
[![Documentation](https://img.shields.io/badge/documentation-yes-brightgreen.svg)](https://alkemi.atlassian.net/wiki/spaces/EI/pages/2949225/Data+Relay)

> The DR ( Data Relay) only has one function. This function is to relay the trade completion information to the currently completed oracles and the VWAP index service. This is done by using either rest or WebSockets to facilitate the data transfer. The Oracles will connect to the DR’s to collect this information. DR’s will be created as a micro-service that way we can have multiple data relays available for redundancy to the oracles.

## Requirement
An application configuration file must be present in `/configs/config.json`. If this file is not present, application defaults to an auto-generated `/configs/dev.json` configuration file.

## Install

```sh
go build bitbucket.org/project-alkemi/dr-discovery-service/cmd/dr-discovery-service
```

## Usage

```sh
go run bitbucket.org/project-alkemi/dr-discovery-service/cmd/dr-discovery-service
```

## Docker
```shell script
# build
docker build -t dr-discovery-service bitbucket.org/project-alkemi/dr-discovery-service/Dockerfile

# run
docker run -it -p 7060:7060 dr-discovery-service
```

## Run tests

```sh
go test bitbucket.org/project-alkemi/dr-discovery-service/cmd/dr-discovery-service
```

## To Clean
```sh
go clean bitbucket.org/project-alkemi/dr-discovery-service/cmd/dr-discovery-service
```

## To Generate Documentation
```sh
swag init -g cmd/dr-discovery-service/main.go --output docs/swagger/
```

## Author

👤 **Raynaldo Rivera**

* Github: [@R4stl1n](https://github.com/R4stl1n)

## 🤝 Contributing

Contributions, issues and feature requests are welcome!

Feel free to check [issues page](https://alkemi.atlassian.net/jira/software/projects/CD/boards/4).
