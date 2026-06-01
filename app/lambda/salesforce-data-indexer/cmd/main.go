package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func handleRequest(ctx context.Context, s3Event events.S3Event) error {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("unable to load SDK config, %v", err)
	}

	client := s3.NewFromConfig(cfg)

	for _, record := range s3Event.Records {
		bucket := record.S3.Bucket.Name
		key := record.S3.Object.Key

		parts := strings.Split(key, "/")
		if len(parts) != 5 {
			log.Printf("Unexpected key structure: %s", key)
			continue
		}
		workOrderID := parts[3]
		timestamp := parts[4]

		log.Printf("Processing Work Order: %s, Timestamp: %s", workOrderID, timestamp)

		result, err := client.GetObject(ctx, &s3.GetObjectInput{
			Bucket: &bucket,
			Key:    &key,
		})
		if err != nil {
			return fmt.Errorf("failed to get object, %v", err)
		}
		defer result.Body.Close()

		var data map[string]interface{}
		if err := json.NewDecoder(result.Body).Decode(&data); err != nil {
			return fmt.Errorf("failed to decode JSON, %v", err)
		}

		log.Printf("Parsed JSON data for Work Order %s: %+v", workOrderID, data)
	}

	return nil
}

func main() {
	lambda.Start(handleRequest)
}
