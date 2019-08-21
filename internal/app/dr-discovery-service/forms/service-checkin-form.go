package forms

import "time"

type ServiceCheckInForm struct {
	ServiceUUID string    `json:"service_uuid" form:"service_uuid" query:"service_uuid"`
	SentTime    time.Time `json:"sent_time" form:"sent_time" query:"sent_time"`
}
