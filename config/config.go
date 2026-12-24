package config

import "github.com/spf13/viper"

//ini akan menjadi pusat configurasi dari aplikasi ini,
//karena didalam file ini terdapat semua struct yang akan digunakan untuk menyimpan data configurasi dari aplikasi ini.

type App struct {
	AppPort string `json:"app_port"`
	AppEnv  string `json:"app_env"`

	JwtSecretKey string `json:"jwt_secret_key"` //ini ada untuk menyimpan data secret key dari jwt, yang akan digunakan untuk membuat token jwt.
	JwtIssuer    string `json:"jwt_issuer"`     //ini ada untuk menyimpan data issuer dari jwt, yang akan digunakan untuk membuat token jwt.
}

type PsqlDB struct {
	Host      string `json:"host"`
	Port      string `json:"port"`
	User      string `json:"user"`
	Password  string `json:"password"`
	DBName    string `json:"db_name"`
	DBMaxOpen int    `json:"db_max_open"` //ini ada untuk db max open connection, yang akan digunakan untuk mengatur jumlah koneksi yang dibuka ke database postgresql.
	DBMaxIdle int    `json:"db_max_idle"` //ini ada untuk db max idle connection, yang akan digunakan untuk mengatur jumlah koneksi yang tidak digunakan.
}

type CloudflareR2 struct {
	Name      string `json:"name"`
	ApiKey    string `json:"api_key"`
	ApiSecret string `json:"api_secret"`
	Token     string `json:"token"`
	AccountId string `json:"account_id"`
	PublicUrl string `json:"public_url"`
	Endpoint  string `json:"endpoint"`
}

// menampung semua struct
type Config struct {
	App  App
	Psql PsqlDB
	R2   CloudflareR2
}

// menggunakan go viper
//berguna untuk mengambil dan men set up value dari env ke struct config
func NewConfig() *Config {
	return &Config{
		App: App{
			AppPort:      viper.GetString("APP_PORT"),
			AppEnv:       viper.GetString("APP_ENV"),
			JwtSecretKey: viper.GetString("JWT_SECRET_KEY"),
			JwtIssuer:    viper.GetString("JWT_ISSUER"),
		},
		Psql: PsqlDB{
			Host:      viper.GetString("DATABASE_HOST"),
			Port:      viper.GetString("DATABASE_PORT"),
			User:      viper.GetString("DATABASE_USER"),
			Password:  viper.GetString("DATABASE_PASSWORD"),
			DBName:    viper.GetString("DATABASE_NAME"),
			DBMaxOpen: viper.GetInt("DATABASE_MAX_OPEN_CONNECTION"),
			DBMaxIdle: viper.GetInt("DB_MAX_IDLE_CONNECTION"),
		},
		R2: CloudflareR2{
			Name:      viper.GetString("CLOUDFLARE_R2_BUCKET_NAME"),
			ApiKey:    viper.GetString("CLOUDFLARE_R2_API_KEY"),
			ApiSecret: viper.GetString("CLOUDFLARE_R2_API_SECRET"),
			Token:     viper.GetString("CLOUDFLARE_R2_TOKEN"),
			AccountId: viper.GetString("CLOUDFLARE_R2_ACCOUNT_ID"),
			PublicUrl: viper.GetString("CLOUDFLARE_R2_PUBLIC_URL"),
			Endpoint:  viper.GetString("CLOUDFLARE_R2_ENDPOINT"),
		},
	}
}
