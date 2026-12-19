package objectstorage

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func (s *Storage) Copy(sourceKey, destKey, contentType string) error {
	_, err := s.client.CopyObject(context.Background(), &s3.CopyObjectInput{
		Bucket:             aws.String(s.bucket),
		Key:                aws.String(destKey),
		CopySource:         aws.String(s.bucket + "/" + sourceKey),
		ContentType:        aws.String(contentType),
		CacheControl:       aws.String(cacheControl),
		ContentDisposition: aws.String(contentDisposition),
		MetadataDirective:  types.MetadataDirectiveReplace,
	})
	if err != nil {
		return fmt.Errorf("cannot copy object: %w", err)
	}

	return nil
}
