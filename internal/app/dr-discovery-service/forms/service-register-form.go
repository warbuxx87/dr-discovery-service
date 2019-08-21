package forms

type ServiceRegisterForm struct {
	ServiceAlias string `json:"service_alias" form:"service_alias" query:"service_alias"`
	RegisterKey  string `json:"register_key" form:"register_key" query:"register_key"`
}
