package responses

import "bitbucket.org/project-alkemi/odr-discovery-service/internal/app/odr-discovery-service/models"

type AllServicesResponse struct {
	Success      bool                  `json:"success" form:"success" query:"success"`
	ErrorMessage string                `json:"error_message" form:"error_message" query:"error_message"`
	Services     []models.ServiceModel `json:"services" form:"services" query:"services"`
}
