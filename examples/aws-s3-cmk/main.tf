terraform {
  required_providers {
    cryptkeeper = {
      source  = "cryptkeeperhq/cryptkeeper"
      version = "~> 0.1"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "cryptkeeper" {
  # Or set CRYPTKEEPER_URL and CRYPTKEEPER_TOKEN environment variables
  endpoint = "https://cryptkeeper.corp.internal:8000"
}

# 1. Provision an AWS KMS Customer-Managed Key governed by CryptKeeper lifecycle & WAL
resource "cryptkeeper_kms_key" "s3_analytics_cmk" {
  name       = "prod-s3-analytics-cmk"
  algorithm  = "AES-256-GCM"
  backend_id = "aws-prod-us-east-1"
  key_mode   = "cloud-native" # or "cloud-byok" for BYOK kill-switch
  tags = {
    owner       = "data-platform"
    app         = "analytics-lake"
    env         = "production"
    cost_center = "CC-4100"
  }
}

# 2. Apply the CryptKeeper-governed AWS KMS ARN directly to an S3 bucket
resource "aws_s3_bucket" "analytics" {
  bucket = "corp-prod-analytics-lake"
}

resource "aws_s3_bucket_server_side_encryption_configuration" "analytics" {
  bucket = aws_s3_bucket.analytics.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm     = "aws:kms"
      kms_master_key_id = cryptkeeper_kms_key.s3_analytics_cmk.external_ref
    }
    bucket_key_enabled = true
  }
}

# 3. Provision a Secrets Vault namespace & grant a KMIP client cert scoped RBAC access
resource "cryptkeeper_secret_namespace" "analytics_ns" {
  path = "/projects/analytics"
  tags = {
    owner = "data-platform"
    env   = "production"
  }
}

resource "cryptkeeper_role_binding" "kmip_workload" {
  principal_type    = "mtls_cert"
  principal_id      = "analytics-kmip-client"
  role              = "kms-operator"
  resource_type     = "kms"
  resource_patterns = ["prod-s3-analytics-*"]
  actions           = ["read", "encrypt", "decrypt"]
}

output "aws_kms_cmk_arn" {
  value = cryptkeeper_kms_key.s3_analytics_cmk.external_ref
}
