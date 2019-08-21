package forms

type ServiceRegisterForm struct {
	Alias       string `json:"alias" form:"alias" query:"alias"`
	RegisterKey string `json:"register_key" form:"register_key" query:"register_key"`
}
