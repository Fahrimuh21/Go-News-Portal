package config

//ini akan untuk configurasi cloudflare r2,
// disini lah seperti jembatan untuk menghubungkan aplikasi dengan cloudflare r2,

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config" //untuk mencegah nama yang sama
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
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

func (cfg Config) NewR2Client() (*s3.Client, error) {
	if strings.TrimSpace(cfg.R2.ApiKey) == "" || strings.TrimSpace(cfg.R2.ApiSecret) == "" {
		return nil, fmt.Errorf("CLOUDFLARE_R2_API_KEY and CLOUDFLARE_R2_API_SECRET must be set")
	}

	endpoint := strings.TrimSpace(cfg.R2.Endpoint)
	if endpoint == "" {
		accountID := strings.TrimSpace(cfg.R2.AccountId)
		if accountID == "" {
			return nil, fmt.Errorf("CLOUDFLARE_R2_ENDPOINT or CLOUDFLARE_R2_ACCOUNT_ID must be set")
		}
		endpoint = fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID)
	}

	parsedEndpoint, err := url.Parse(endpoint)
	if err != nil || (parsedEndpoint.Scheme != "http" && parsedEndpoint.Scheme != "https") || parsedEndpoint.Host == "" {
		return nil, fmt.Errorf("invalid Cloudflare R2 endpoint %q: expected an http or https URL", endpoint)
	}

	client := s3.NewFromConfig(cfg.LoadAwsConfig(), func(options *s3.Options) {
		options.BaseEndpoint = aws.String(endpoint)
		options.UsePathStyle = true
	})
	return client, nil
}
