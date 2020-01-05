package api

import (
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/forms"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/models"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/responses"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/util"
	"github.com/getsentry/sentry-go"
	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"
	"github.com/sirupsen/logrus"
	"net/http"
	"time"
)

// RegisterServiceAction with the service registry godoc
// @Summary Registers a services with the service registry
// @Description Registers a services with the service registry
// @Accept  json
// @Produce  json
// @Tags Public
// @Param serviceRegisterForm body forms.ServiceRegisterForm true "Service Register Form"
// @Success 200 {object} responses.ServiceRegistrationResponse ""
// @Failure 200 {object} responses.ServiceRegistrationResponse ""
// @Router /v1/action/register_service [post]
func RegisterServiceAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceRegisterForm := new(forms.ServiceRegisterForm)

	jsonBindError := cc.Context.Bind(serviceRegisterForm)

	if jsonBindError != nil {
		logrus.Error(jsonBindError)
		sentry.CaptureException(jsonBindError)
		return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	if serviceRegisterForm.RegisterKey == cc.AppContext.Config.RegisterKey {

		var serviceModel models.ServiceModel

		findError := cc.AppContext.Database.Find(&serviceModel, "alias = ?", serviceRegisterForm.Alias).Error

		if findError == nil {
			return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrServiceAlreadyRegisteredError, Success: false})
		}

		serviceModel.UUID = uuid.NewV4().String()
		serviceModel.AccessToken = uuid.NewV4().String()
		serviceModel.LastCheckIn = time.Now().UTC()
		serviceModel.Alias = serviceRegisterForm.Alias
		serviceModel.Active = true

		saveModelError := cc.AppContext.Database.Save(&serviceModel).Error

		if saveModelError != nil {
			logrus.Error(saveModelError)
			sentry.CaptureException(saveModelError)
			return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrFailedToSaveServiceError, Success: false})
		}

		return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: "", Success: true, ServiceUUID: serviceModel.UUID, ServiceAccessToken: serviceModel.AccessToken})
	}

	return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrInvalidRegisterKeyError, Success: false})

}

// UnRegisters a service from the service registry godoc
// @Summary Removes a service from the service registry
// @Description Removes a service from the service registry
// @Accept  json
// @Produce  json
// @Tags Public
// @Param unRegisterServiceForm body forms.ServiceUnRegisterForm true "Service UnRegister Form"
// @Success 200 {object} responses.ServiceRegistrationResponse ""
// @Failure 200 {object} responses.ServiceRegistrationResponse ""
// @Router /v1/action/unregister_service [post]
func UnRegisterServiceAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceUnRegisterForm := new(forms.ServiceUnRegisterForm)

	jsonBindError := cc.Context.Bind(serviceUnRegisterForm)

	if jsonBindError != nil {
		logrus.Error(jsonBindError)
		sentry.CaptureException(jsonBindError)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	var serviceModel models.ServiceModel

	findError := cc.AppContext.Database.Find(&serviceModel, "uuid = ?", serviceUnRegisterForm.UUID).Error

	if findError != nil {
		logrus.Error(findError)
		sentry.CaptureException(findError)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrServiceNotFoundError, Success: false})
	}

	if serviceUnRegisterForm.AccessToken == serviceModel.AccessToken {

		deleteError := cc.AppContext.Database.Unscoped().Delete(&serviceModel).Error

		if deleteError != nil {
			logrus.Error(deleteError)
			sentry.CaptureException(deleteError)
			return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrServiceCouldNotBeRemovedError, Success: false})
		}

		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: "", Success: true})

	}

	return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrInvalidAccessTokenError, Success: false})

}

// Retrieve list of current services godoc
// @Summary Returns a list of all current services that are active
// @Description Returns a list of all current services that are active
// @Accept  json
// @Produce  json
// @Tags Public
// @Success 200 {object} responses.AllServicesResponse ""
// @Failure 200 {object} responses.AllServicesResponse ""
// @Router /v1/action/retrieve_services [get]
func RetrieveAllServicesAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	var allServices []models.ServiceModel

	findError := cc.AppContext.Database.Find(&allServices).Error

	if findError != nil {
		logrus.Error(findError)
		sentry.CaptureException(findError)
		return c.JSON(http.StatusOK, &responses.AllServicesResponse{ErrorMessage: util.StrRetrievingAllServicesError, Success: false})
	}

	var servicesToReturn []models.ServiceModel

	// Sanitize the services to remove protected access tokens
	for _, element := range allServices {
		element.AccessToken = ""
		servicesToReturn = append(servicesToReturn, element)
	}
	return c.JSON(http.StatusOK, &responses.AllServicesResponse{ErrorMessage: "", Services: servicesToReturn, Success: true})
}

// Registered Service Checkin godoc
// @Summary Performs a checkin action for a specified service
// @Description Performs a checkin action for a specified service
// @Accept  json
// @Produce  json
// @Tags Public
// @Param serviceCheckInForm body forms.ServiceCheckInForm true "Service CheckIn Form"
// @Success 200 {object} responses.SuccessFailureResponse ""
// @Failure 200 {object} responses.SuccessFailureResponse ""
// @Router /v1/action/service_check_in [post]
func ServiceCheckinAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceCheckInForm := new(forms.ServiceCheckInForm)

	jsonBindError := cc.Context.Bind(serviceCheckInForm)

	if jsonBindError != nil {
		logrus.Error(jsonBindError)
		sentry.CaptureException(jsonBindError)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	var serviceModel models.ServiceModel

	findError := cc.AppContext.Database.Find(&serviceModel, "uuid = ?", serviceCheckInForm.UUID).Error

	if findError != nil {
		logrus.Error(findError)
		sentry.CaptureException(findError)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrServiceNotFoundError, Success: false})
	}

	if serviceCheckInForm.AccessToken == serviceModel.AccessToken {

		serviceModel.LastCheckIn = time.Now().UTC()
		serviceModel.Active = true

		updateError := cc.AppContext.Database.Save(serviceModel).Error

		if updateError != nil {
			logrus.Error(updateError)
			sentry.CaptureException(updateError)
			return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrFailedToUpdateServiceError, Success: false})
		}

		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: "", Success: true})

	} else {
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrInvalidAccessTokenError, Success: false})
	}
}
