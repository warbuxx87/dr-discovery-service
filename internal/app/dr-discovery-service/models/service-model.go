package models

import (
	"github.com/jinzhu/gorm"
	"time"
)

type ServiceModel struct {
	gorm.Model

	UUID         string    `json:"uuid" form:"uuid" query:"uuid"`
	Active       bool      `json:"active" form:"active" query:"active"`
	ServiceAlias string    `json:"service_alias" form:"service_alias" query:"service_alias"`
	LastCheckIn  time.Time `json:"last_check_in" form:"last_check_in" query:"last_check_in"`
}
