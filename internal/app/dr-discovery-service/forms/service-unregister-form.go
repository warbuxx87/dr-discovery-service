package forms

type ServiceUnRegisterForm struct {
	ServiceUUID string `json:"service_uuid" form:"service_uuid" query:"service_uuid"`
	RegisterKey string `json:"register_key" form:"register_key" query:"register_key"`
}
