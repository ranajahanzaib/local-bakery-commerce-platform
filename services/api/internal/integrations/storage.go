package integrations

import (
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type ObjectStore struct {
	client *s3.Client
	bucket string
}

func NewObjectStore(ctx context.Context, bucket, endpoint string) (*ObjectStore, error) {
	cfg, e := config.LoadDefaultConfig(ctx)
	if e != nil {
		return nil, e
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
	})
	return &ObjectStore{client: client, bucket: bucket}, nil
}
func (s *ObjectStore) PutImage(ctx context.Context, key, contentType string, body io.Reader) error {
	_, e := s.client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key), ContentType: aws.String(contentType), Body: body})
	return e
}

func (s *ObjectStore) GetImage(ctx context.Context, key string) (io.ReadCloser, string, error) {
	out, e := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if e != nil {
		return nil, "", e
	}
	return out.Body, aws.ToString(out.ContentType), nil
}
