package responses

type ServiceRegistrationResponse struct {
	Success            bool   `json:"success" form:"success" query:"success"`
	ErrorMessage       string `json:"error_message" form:"error_message" query:"error_message"`
	ServiceUUID        string `json:"service_uuid" form:"service_uuid" query:"service_uuid"`
	ServiceAccessToken string `json:"service_access_token" form:"service_access_token" query:"service_access_token"`
}
