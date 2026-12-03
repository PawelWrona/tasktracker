package storage

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type R2Storage struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucket        string
}

func NewR2Storage(
	ctx context.Context,
	bucketName string,
	accessKeyId string,
	secretAccessKey string,
	endpointUrl string,
) (*R2Storage, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyId, secretAccessKey, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpointUrl)
	})

	presignClient := s3.NewPresignClient(client)

	return &R2Storage{
		client:        client,
		presignClient: presignClient,
		bucket:        bucketName,
	}, nil
}

func (s *R2Storage) Upload(ctx context.Context, key string, data []byte) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String("image/jpeg"),
	})

	return err
}

func (s *R2Storage) GetSignedUrl(ctx context.Context, key string) (string, error) {
	req, err := s.presignClient.PresignGetObject(
		ctx,
		&s3.GetObjectInput{
			Bucket: aws.String(s.bucket),
			Key:    aws.String(key),
		},
		func(o *s3.PresignOptions) {
			o.Expires = 20 * time.Minute
		},
	)
	if err != nil {
		log.Printf("Couldn't get a presigned request for bucket %v with key %v: %v\n", s.bucket, key, err)
		return "", fmt.Errorf("Failed to generate avatar url: %w", err)
	}

	return req.URL, nil
}

// func (s *R2Storage) Get(ctx context.Context, key string) ([]byte, error) {
// 	obj, err := s.client.GetObject(ctx, &s3.GetObjectInput{
// 		Bucket: aws.String(s.bucket),
// 		Key:    aws.String(key),
// 	})
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer obj.Body.Close()

// 	data, err := io.ReadAll(obj.Body)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return data, err
// }

func (s *R2Storage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})

	return err
}
