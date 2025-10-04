# Student Marksheet Generator (AWS Lambda + Go)

This project demonstrates how to use **AWS Lambda with Go** to generate student marksheet PDFs when a JSON file is uploaded to a specific S3 bucket.

---

## 🚀 Project Overview
- Upload a JSON file (containing student marksheet data) to an S3 bucket.
- The upload event triggers a **Lambda function** written in Go.
- The Lambda function reads the JSON, generates a **PDF marksheet**, and stores it in the  another S3 bucket.

---


## ⚡ Lambda Setup

### 1. Build the Go Binary
```bash
GOOS=linux GOARCH=amd64 go build -o bootstrap main.go
zip function.zip bootstrap
```

### 2. Create Lambda Function
- Upload: `function.zip`

### 3. IAM Permissions
Attach the following permissions to your Lambda execution role:
- `s3:GetObject`
- `s3:PutObject`
- `logs:CreateLogGroup`
- `logs:CreateLogStream`
- `logs:PutLogEvents`

### 4. S3 Event Trigger
Go to your S3 bucket and configure an event notification or you can set trigger in lambda function

---

## 📜 Example JSON (marksheet.json)
```json
{
  "student_id": "123",
  "name": "John Doe",
  "subjects": {
    "Math": 85,
    "Science": 90,
    "English": 78
  }
}
```

---

## 🖨️ Output PDF
The Lambda function will generate a PDF marksheet similar to:

```
Marksheet: John Doe

Math: 85
Science: 90
English: 78
```

---

## 🔧 Deployment Script (Optional)
You can automate packaging and deployment with:
```bash
#!/bin/bash
GOOS=linux GOARCH=amd64 go build -o bootstrap main.go
zip function.zip bootstrap
```
upload to lambda function code
---

## ✅ Notes
- The compiled binary inside the zip **must** be named `bootstrap`.
- Make sure your bucket trigger is correctly configured.

---

## 🎯 Future Improvements
- Email PDFs to students via SES.
- Add QR code to verify authenticity.
