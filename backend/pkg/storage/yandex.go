package storage

import (
	"context"
	"fmt"

	"SGRS/internal/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type YandexStorageProvider struct {
	client    *s3.Client
	bucket    string
	publicURL string
}

func NewYandexStorageProvider(cfg config.FileStorageConfig) (*YandexStorageProvider, error) {
	resolver := aws.EndpointResolverWithOptionsFunc(
		func(service, region string, options ...any) (aws.Endpoint, error) {
			return aws.Endpoint{URL: "https://storage.yandexcloud.net"}, nil
		},
	)

	awsCfg := aws.Config{
		Region:                      "ru-central1",
		Credentials:                 credentials.NewStaticCredentialsProvider(cfg.AccessKeyId, cfg.SecretAccessKey, ""),
		EndpointResolverWithOptions: resolver,
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	return &YandexStorageProvider{
		client:    client,
		bucket:    cfg.Bucket,
		publicURL: fmt.Sprintf("https://storage.yandexcloud.net/%s", cfg.Bucket),
	}, nil
}

func (p *YandexStorageProvider) Upload(ctx context.Context, in UploadInput) (string, error) {
	_, err := p.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(p.bucket),
		Key:         aws.String(in.ObjectKey),
		Body:        in.File,
		ContentType: aws.String(in.ContentType),
	})
	if err != nil {
		return "", fmt.Errorf("yandex storage upload failed: %w", err)
	}
	return fmt.Sprintf("%s/%s", p.publicURL, in.ObjectKey), nil
}

func (p *YandexStorageProvider) Delete(ctx context.Context, objectKey string) error {
	_, err := p.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return fmt.Errorf("yandex storage delete failed: %w", err)
	}
	return nil
}
