package api

import (
	"bitbucket.org/project-alkemi/odr-discovery-service/internal/app/odr-discovery-service/models"
	"bitbucket.org/project-alkemi/odr-discovery-service/internal/app/odr-discovery-service/responses"
	"bitbucket.org/project-alkemi/odr-discovery-service/internal/app/odr-discovery-service/util"
	"github.com/getsentry/raven-go"
	"github.com/labstack/echo/v4"
	"net/http"
	"time"
)

func RegisterServiceAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceModelSubmitted := new(models.ServiceModel)

	jsonBindError := cc.Context.Bind(serviceModelSubmitted)

	if jsonBindError != nil {
		raven.CaptureError(jsonBindError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	var serviceModel models.ServiceModel

	findError := cc.AppContext.Database.Find(&serviceModel, "uuid", serviceModelSubmitted.UUID).Error

	if findError == nil {
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrServiceAlreadyRegisteredError, Success: false})
	}

	saveModelError := cc.AppContext.Database.Save(&serviceModel).Error

	if saveModelError != nil {
		raven.CaptureError(saveModelError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrFailedToSaveServiceError, Success: false})
	}

	return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: "", Success: true})

}

func UnRegisterServiceAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceModelSubmitted := new(models.ServiceModel)

	jsonBindError := cc.Context.Bind(serviceModelSubmitted)

	if jsonBindError != nil {
		raven.CaptureError(jsonBindError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	var serviceModel models.ServiceModel

	findError := cc.AppContext.Database.Find(&serviceModel, "uuid", serviceModelSubmitted.UUID).Error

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

func RetrieveAllServicesAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	var allServices []models.ServiceModel

	findError := cc.AppContext.Database.Find(&allServices).Error

	if findError != nil {
		raven.CaptureError(findError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrRetrievingAllServicesError, Success: false})
	}

	return c.JSON(http.StatusOK, &responses.AllServicesResponse{ErrorMessage: "", Services: allServices, Success: true})
}

func ServiceCheckinAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	serviceModelSubmitted := new(models.ServiceModel)

	jsonBindError := cc.Context.Bind(serviceModelSubmitted)

	if jsonBindError != nil {
		raven.CaptureError(jsonBindError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrIncorrectParametersPassed, Success: false})
	}

	var serviceModel models.ServiceModel

	findError := cc.AppContext.Database.Find(&serviceModel, "uuid", serviceModelSubmitted.UUID).Error

	if findError != nil {
		raven.CaptureError(findError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrServiceNotFoundError, Success: false})
	}

	serviceModel.LastCheckIn = time.Now().UTC()

	updateError := cc.AppContext.Database.Save(serviceModel).Error

	if updateError != nil {
		raven.CaptureError(updateError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrFailedToUpdateServiceError, Success: false})
	}

	return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: "", Success: true})

}
