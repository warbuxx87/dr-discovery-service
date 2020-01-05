package responses

type HealthCheckResponse struct {
	CurrentlyHealthy         bool
	ServerLoad               int
	ServicesRegistered       int
	CheckinAmount            int
	AuthenticationErrors     int
	DatabaseConnectionErrors int
}
