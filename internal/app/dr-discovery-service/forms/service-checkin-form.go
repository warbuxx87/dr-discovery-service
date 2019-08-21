package forms

import "time"

type ServiceCheckInForm struct {
	UUID        string    `json:"uuid" form:"uuid" query:"uuid"`
	AccessToken string    `json:"access_token" form:"access_token" query:"access_token"`
	SentTime    time.Time `json:"sent_time" form:"sent_time" query:"sent_time"`
}
