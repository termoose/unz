package provider

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"git.sr.ht/~birkedal/unz/internal/progress"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type s3Provider struct {
	uri    string
	bucket string
	key    string
	client *s3.Client
	object *s3.GetObjectOutput
}

// S3ProviderFactory creates S3-based providers
type S3ProviderFactory struct{}

func (s *S3ProviderFactory) CanHandle(input string) bool {
	u, err := url.Parse(input)
	if err != nil {
		return false
	}
	return u.Scheme == "s3"
}

func (s *S3ProviderFactory) Create(input string) (SourceProvider, error) {
	u, err := url.Parse(input)
	if err != nil {
		return nil, fmt.Errorf("invalid S3 URI: %w", err)
	}

	bucket := u.Host
	key := strings.TrimPrefix(u.Path, "/")

	if bucket == "" {
		return nil, fmt.Errorf("S3 URI must specify a bucket: %s", input)
	}
	if key == "" {
		return nil, fmt.Errorf("S3 URI must specify a key: %s", input)
	}

	// Load AWS config with a default region
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("us-east-1"), // Default region for initial bucket lookup
	)
	if err != nil {
		return nil, fmt.Errorf("unable to load AWS config: %w", err)
	}

	// First, determine the bucket's region using GetBucketLocation
	// This avoids the 301 redirect issue
	region, err := getBucketRegion(ctx, cfg, bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to determine bucket region: %w", err)
	}

	// Update config with the correct region
	cfg.Region = region

	// Create S3 client with the correct region
	client := s3.NewFromConfig(cfg)

	// Get the object
	result, err := client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get S3 object s3://%s/%s: %w", bucket, key, err)
	}

	return &s3Provider{
		uri:    input,
		bucket: bucket,
		key:    key,
		client: client,
		object: result,
	}, nil
}

// getBucketRegion determines the region where a bucket is located
func getBucketRegion(ctx context.Context, cfg aws.Config, bucket string) (string, error) {
	// Create a client with the default region
	client := s3.NewFromConfig(cfg)

	// Use GetBucketLocation to determine the bucket's region
	result, err := client.GetBucketLocation(ctx, &s3.GetBucketLocationInput{
		Bucket: &bucket,
	})

	if err != nil {
		return "", fmt.Errorf("unable to get bucket location for %s: %w", bucket, err)
	}

	// The LocationConstraint field contains the region
	// If it's empty or nil, the bucket is in us-east-1
	if result.LocationConstraint == "" {
		return "us-east-1", nil
	}

	return string(result.LocationConstraint), nil
}

func (p *s3Provider) Open() (io.Reader, error) {
	return p.object.Body, nil
}

func (p *s3Provider) Close() error {
	if p.object != nil && p.object.Body != nil {
		return p.object.Body.Close()
	}
	return nil
}

func (p *s3Provider) CanSeek() bool {
	return false // S3 streams are not seekable by default
}

func (p *s3Provider) GetSeeker() io.ReadSeeker {
	return nil
}

func (p *s3Provider) GetSize() int64 {
	if p.object != nil && p.object.ContentLength != nil {
		return *p.object.ContentLength
	}
	return 0
}

func (p *s3Provider) GetPath() string {
	return p.uri
}

func (p *s3Provider) SetupProgress(reporter progress.Reporter) {
	if reporter != nil {
		reporter.SetDownloadingAndExtracting() // S3 is like HTTP - downloading
		reporter.SetFile(p.uri)
		if size := p.GetSize(); size > 0 {
			reporter.SetTotal(size)
		}
	}
}

func (p *s3Provider) CanTrackProgress() bool {
	return true // S3 streams can always track progress
}
