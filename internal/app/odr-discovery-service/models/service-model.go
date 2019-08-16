package models

import (
	"github.com/jinzhu/gorm"
	"time"
)

type ServiceModel struct {
	gorm.Model

	UUID        string    `json:"uuid" form:"uuid" query:"uuid"`
	Ip          string    `json:"ip" form:"ip" query:"ip"`
	Port        string    `json:"port" form:"port" query:"port"`
	LastCheckIn time.Time `json:"last_check_in" form:"last_check_in" query:"last_check_in"`
	Active      bool      `json:"active" form:"active" query:"active"`
}
