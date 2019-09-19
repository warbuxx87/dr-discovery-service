package util 

import (
	"github.com/sirupsen/logrus"
	"github.com/getsentry/sentry-go"
	"time"
	"bitbucket.org/project-alkemi/dr-discovery-service/internal/app/dr-discovery-service/models"
)

func ServiceUpdateHeartbeatCheck(seconds int, dataContext *DataContext) {

		for {

			var allServices []models.ServiceModel

			findError := dataContext.Database.Find(&allServices).Error

			if findError != nil {
				logrus.Error(findError)
				sentry.CaptureException(findError)
			}

			for _, element := range allServices {

				currentTime := time.Now().UTC()
				difference := currentTime.Sub(element.LastCheckIn)

				if difference.Seconds() >= float64(seconds) {

					logrus.Info("Service (" + element.UUID + " - " + element.Alias + ") : Removed from registry due to checkin timeout")

					deleteError := dataContext.Database.Unscoped().Delete(&element).Error

					if deleteError != nil {
						logrus.Error(deleteError)
						sentry.CaptureException(deleteError)
					}

				}
			}

			time.Sleep(time.Duration(seconds/2) * time.Second)
		}

	}
