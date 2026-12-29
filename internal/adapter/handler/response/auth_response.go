package response

type SuccesAuthResponse struct {
	Meta
	AccessToken string `json:"acces_token"`
	ExpiresAt   int64  `json:"expires_at"`
}
