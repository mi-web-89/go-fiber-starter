package auth

type RegisterRequest struct {
	Username   string `json:"username" validate:"required"`
	Email      string `json:"email" validate:"required,email"`
	Password   string `json:"password" validate:"required,min=8,maxBytes=72,containsUppercaseLetter,containsLowercaseLetter,containsNumber,containsSpecialCharacter"`
	Address    string `json:"address" validate:"required"`
	ProvinceID uint   `json:"province_id" validate:"required"`
	CityID     uint   `json:"city_id" validate:"required"`
	DistrictID uint   `json:"district_id" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,maxBytes=72"`
}
