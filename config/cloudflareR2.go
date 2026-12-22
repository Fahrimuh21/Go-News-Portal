package config

//ini akan untuk configurasi cloudflare r2,
// disini lah seperti jembatan untuk menghubungkan aplikasi dengan cloudflare r2,

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config" //untuk mencegah nama yang sama
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/rs/zerolog/log"
)

func (cfg Config) LoadAwsConfig() aws.Config {
	conf, err := awsConfig.LoadDefaultConfig(context.TODO(), //untuk mencegah nama yang sama
		awsConfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.R2.ApiKey,
			cfg.R2.ApiSecret,
			"",
		)), awsConfig.WithRegion("auto"),
	)
	if err != nil {
		log.Fatal().Msgf("unable to load AWS SDK config, %v", err)
	}
	log.Info().Msg("successfully loaded AWS SDK config")
	return conf
}
