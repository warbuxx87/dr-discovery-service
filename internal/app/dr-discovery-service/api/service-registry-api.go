package api

import (
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/forms"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/models"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/responses"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/util"
	"github.com/getsentry/raven-go"
	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"
	"net/http"
	"time"
)

func RegisterServiceAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceRegisterForm := new(forms.ServiceRegisterForm)

	jsonBindError := cc.Context.Bind(serviceRegisterForm)

	if jsonBindError != nil {
		raven.CaptureError(jsonBindError, nil)
		return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	if serviceRegisterForm.RegisterKey == cc.AppContext.Config.RegisterKey {

		var serviceModel models.ServiceModel

		findError := cc.AppContext.Database.Find(&serviceModel, "service_alias", serviceRegisterForm.ServiceAlias).Error

		if findError == nil {
			return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrServiceAlreadyRegisteredError, Success: false})
		}

		serviceModel.UUID = uuid.NewV4().String()

		saveModelError := cc.AppContext.Database.Save(&serviceModel).Error

		if saveModelError != nil {
			raven.CaptureError(saveModelError, nil)
			return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrFailedToSaveServiceError, Success: false})
		}

		return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: "", Success: true, ServiceUUID: serviceModel.UUID})
	}

	return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrInvalidRegisterKeyError, Success: false})

}

func UnRegisterServiceAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceUnRegisterForm := new(forms.ServiceUnRegisterForm)

	jsonBindError := cc.Context.Bind(serviceUnRegisterForm)

	if jsonBindError != nil {
		raven.CaptureError(jsonBindError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	if serviceUnRegisterForm.RegisterKey == cc.AppContext.Config.RegisterKey {

		var serviceModel models.ServiceModel

		findError := cc.AppContext.Database.Find(&serviceModel, "uuid", serviceUnRegisterForm.ServiceUUID).Error

		if findError != nil {
			raven.CaptureError(findError, nil)
			return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrServiceNotFoundError, Success: false})
		}

		deleteError := cc.AppContext.Database.Unscoped().Delete(&serviceModel).Error

		if deleteError != nil {
			raven.CaptureError(deleteError, nil)
			return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrServiceCouldNotBeRemovedError, Success: false})
		}

		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: "", Success: true})

	}

	return c.JSON(http.StatusOK, &responses.ServiceRegistrationResponse{ErrorMessage: util.StrInvalidRegisterKeyError, Success: false})

}

func RetrieveAllServicesAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	var allServices []models.ServiceModel

	findError := cc.AppContext.Database.Find(&allServices).Error

	if findError != nil {
		raven.CaptureError(findError, nil)
		return c.JSON(http.StatusOK, &responses.AllServicesResponse{ErrorMessage: util.StrRetrievingAllServicesError, Success: false})
	}

	return c.JSON(http.StatusOK, &responses.AllServicesResponse{ErrorMessage: "", Services: allServices, Success: true})
}

func ServiceCheckinAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceCheckInForm := new(forms.ServiceCheckInForm)

	jsonBindError := cc.Context.Bind(serviceCheckInForm)

	if jsonBindError != nil {
		raven.CaptureError(jsonBindError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	var serviceModel models.ServiceModel

	findError := cc.AppContext.Database.Find(&serviceModel, "uuid", serviceCheckInForm.ServiceUUID).Error

	if findError != nil {
		raven.CaptureError(findError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrServiceNotFoundError, Success: false})
	}

	serviceModel.LastCheckIn = time.Now().UTC()
	serviceModel.Active = true

	updateError := cc.AppContext.Database.Save(serviceModel).Error

	if updateError != nil {
		raven.CaptureError(updateError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrFailedToUpdateServiceError, Success: false})
	}

	return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: "", Success: true})

}
