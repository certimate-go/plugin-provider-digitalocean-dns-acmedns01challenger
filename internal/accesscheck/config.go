package accesscheck

const accessProviderType = "digitalocean"

type accessConfig struct {
	AccessToken string `json:"accessToken"`
}
