package receipts

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3Settings says how to reach a bucket on an S3-compatible service, such as Neon object storage.
type S3Settings struct {
	// Endpoint is the service's URL, for example https://br-x.storage.c-2.us-east-2.aws.neon.tech.
	Endpoint string

	// Region is the service's region, for example us-east-2.
	Region string

	// Bucket is the bucket that holds the receipts. It must exist.
	Bucket string

	// AccessKeyID and SecretAccessKey are the credentials of the bucket.
	AccessKeyID     string
	SecretAccessKey string
}

// S3Store keeps receipts as objects in one bucket of an S3-compatible service, each named by its key.
type S3Store struct {
	// client talks to the service.
	client *minio.Client

	// bucket is the bucket that holds the objects.
	bucket string
}

// NewS3Store returns a store that keeps its objects in the bucket. It does not contact the service.
func NewS3Store(settings S3Settings) (*S3Store, error) {
	endpoint, err := url.Parse(settings.Endpoint)
	if err != nil || endpoint.Host == "" {
		return nil, fmt.Errorf("the object storage endpoint %q is not a URL with a host", settings.Endpoint)
	}

	client, err := minio.New(endpoint.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(settings.AccessKeyID, settings.SecretAccessKey, ""),
		Secure: endpoint.Scheme == "https",
		Region: settings.Region,
		// Neon object storage supports path-style addressing only.
		BucketLookup: minio.BucketLookupPath,
	})
	if err != nil {
		return nil, fmt.Errorf("create the object storage client: %w", err)
	}

	return &S3Store{client: client, bucket: settings.Bucket}, nil
}

// Save writes the content as the object of the key. A put is atomic, so a failed save leaves no
// partial object behind.
func (s *S3Store) Save(ctx context.Context, key uuid.UUID, content []byte) error {
	_, err := s.client.PutObject(ctx, s.bucket, key.String(), bytes.NewReader(content), int64(len(content)), minio.PutObjectOptions{})
	if err != nil {
		return fmt.Errorf("write the receipt object: %w", err)
	}

	return nil
}

// Open returns the object of a key.
func (s *S3Store) Open(ctx context.Context, key uuid.UUID) (io.ReadCloser, error) {
	object, err := s.client.GetObject(ctx, s.bucket, key.String(), minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("open the receipt object: %w", err)
	}

	// The request is sent on the first read, so ask for the size now to find out whether the object exists.
	_, err = object.Stat()
	if err != nil {
		_ = object.Close()

		if minio.ToErrorResponse(err).Code == minio.NoSuchKey {
			return nil, ErrNotFound
		}

		return nil, fmt.Errorf("open the receipt object: %w", err)
	}

	return object, nil
}

// Delete removes the object of a key. S3 reports no error for an object that is already gone.
func (s *S3Store) Delete(ctx context.Context, key uuid.UUID) error {
	err := s.client.RemoveObject(ctx, s.bucket, key.String(), minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("delete the receipt object: %w", err)
	}

	return nil
}

// List returns the objects in the bucket. A name that is not a key is left out.
func (s *S3Store) List(ctx context.Context) ([]Stored, error) {
	stored := []Stored{}

	for object := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{}) {
		if object.Err != nil {
			return nil, fmt.Errorf("list the receipt objects: %w", object.Err)
		}

		key, err := uuid.Parse(object.Key)
		if err != nil {
			continue
		}

		stored = append(stored, Stored{Key: key, ModTime: object.LastModified})
	}

	return stored, nil
}
