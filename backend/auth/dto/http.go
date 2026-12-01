package dto

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	AccessToken string `json:"accessToken"`
	Username    string `json:"username"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
