package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jung-kurt/gofpdf"
)

type Marksheet struct {
	StudentID string         `json:"student_id"`
	Name      string         `json:"name"`
	Subjects  map[string]int `json:"subjects"`
}

var s3Client *s3.Client

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}
	s3Client = s3.NewFromConfig(cfg)
}
func MarksheetGenerator(ctx context.Context, s3Event events.S3Event) error {
	for _, record := range s3Event.Records {
		bucket := record.S3.Bucket.Name
		key := record.S3.Object.Key

		//1: read json file from s3
		obj, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		})
		if err != nil {
			return fmt.Errorf("failed to get object from S3: %v", err)
		}
		defer obj.Body.Close()
		var ms Marksheet
		if err := json.NewDecoder(obj.Body).Decode(&ms); err != nil {
			return fmt.Errorf("failed to decode JSON: %v", err)
		}
		pdf := gofpdf.New("P", "mm", "A4", "")
		pdf.AddPage()
		pdf.SetFont("Arial", "B", 16)
		pdf.Cell(40, 10, fmt.Sprintf("Marksheet - %s", ms.Name))
		pdf.Ln(20)
		pdf.SetFont("Arial", "", 12)
		for subject, marks := range ms.Subjects {
			pdf.Cell(0, 10, fmt.Sprintf("%s: %d", subject, marks))
			pdf.Ln(10)
		}
		var buf bytes.Buffer
		if err := pdf.Output(&buf); err != nil {
			return fmt.Errorf("failed to generate PDF: %v", err)
		}
		// 3. Upload PDF to output bucket
		outputBucket := "student-marksheets-pdf"
		outputKey := ms.StudentID + ".pdf"
		_, err = s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket: aws.String(outputBucket),
			Key:    aws.String(outputKey),
			Body:   bytes.NewReader(buf.Bytes()),
		})
		if err != nil {
			return fmt.Errorf("failed to upload PDF: %v", err)
		}

		log.Printf("PDF generated for %s and uploaded to %s/%s",
			ms.Name, outputBucket, outputKey)
	}

	return nil
}
func main() {
	lambda.Start(MarksheetGenerator)
}
