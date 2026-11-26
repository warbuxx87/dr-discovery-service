# Data Relay Discovery Service

> Go registry service that lets oracles discover live data relays in a distributed market-data network. Echo · GORM · Swagger.

<p>
<img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
<img src="https://img.shields.io/badge/MySQL-4479A1?style=flat-square&logo=mysql&logoColor=white" alt="MySQL" />
<img src="https://img.shields.io/badge/Swagger-85EA2D?style=flat-square&logo=swagger&logoColor=black" alt="Swagger" />
<img src="https://img.shields.io/badge/Sentry-362D59?style=flat-square&logo=sentry&logoColor=white" alt="Sentry" />
</p>

Keeps track of which [data relays](https://github.com/warbuxx87/data-relay-service) are online and where to reach them, so oracles and index services can find a relay to subscribe to.

## Where it fits

Part of Alkemi's distributed market-data platform: a set of Go microservices that collect completed trades from exchange containers, relay them to oracles and a VWAP price index, and settle results on-chain.

```mermaid
flowchart LR
	EX[Exchange containers] -->|completed trades| DR[Data Relay Service]
	SB[Switchboard Service] -. whitelist + service keys .-> DR
	SB -. service keys .-> PI
	DS[Discovery Service] -. relay registry .-> OR
	DR -->|REST / WebSocket| PI[Price Index Service<br/>VWAP]
	DR -->|REST / WebSocket| OR[Oracles / Book-keeper nodes]
	OR -->|settlement votes| SC[(Settlement contract)]
	ADM[Switchboard Dashboard] --> SB
```

## How it works

- `cmd/dr-discovery-service` is the Echo server, with a `-prod` flag for config selection.
- Relay registrations are persisted with GORM, and the API is documented in `docs/swagger`.
- Error handling is standardised across services, with Sentry and logrus logging.

## Stack

Go, MySQL, Swagger, Sentry

## Running locally

```bash
cp configs/config.json.example configs/config.json
go run ./cmd/dr-discovery-service
```

## Credits

Built at Alkemi by Raynaldo Rivera and Curtis Goolsby (2019), as part of the platform I founded and led.

---
<sub>Part of <a href="https://github.com/warbuxx87">Ryan Breen's</a> work · <a href="https://www.linkedin.com/in/breen-ryan/">LinkedIn</a></sub>
