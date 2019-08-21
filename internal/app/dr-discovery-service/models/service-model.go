package models

import (
	"github.com/jinzhu/gorm"
	"time"
)

type ServiceModel struct {
	gorm.Model

	UUID        string    `json:"uuid" form:"uuid" query:"uuid"`
	Active      bool      `json:"active" form:"active" query:"active"`
	Alias       string    `json:"alias" form:"alias" query:"alias"`
	AccessToken string    `json:"access_token" form:"access_token" query:"access_token"`
	LastCheckIn time.Time `json:"last_check_in" form:"last_check_in" query:"last_check_in"`
}
