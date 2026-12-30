# Terraform Provider for CryptKeeper

Declaratively manage **CryptKeeper** Post-Quantum & Classical KMS keys, AWS KMS / Azure Key Vault Cloud CMKs, Secrets Vault namespaces, and resource-scoped RBAC bindings (including KMIP mTLS client cert CNs) via Terraform.

## Resources & Data Sources
- `cryptkeeper_kms_key` — Provision local PQC/classical keys (`ML-KEM-768`, `ML-DSA-65`, `X25519-ML-KEM-768`, `AES-256-GCM`) or Cloud-Native / BYOK CMKs in AWS KMS & Azure Key Vault (exposes `external_ref` ARN/URL for S3/Blob policies).
- `cryptkeeper_secret_namespace` — Manage versioned KV secret namespaces with enterprise metadata tags.
- `cryptkeeper_role_binding` — Manage resource-scoped RBAC bindings for users, `ck_...` service tokens, and `mtls_cert` KMIP clients.
- `data.cryptkeeper_secret` — Read decrypted secrets from CryptKeeper Secrets Vault.

## Quick Example (AWS S3 Bucket Encrypted with CryptKeeper-Managed CMK)

See [`examples/aws-s3-cmk/main.tf`](examples/aws-s3-cmk/main.tf).

## Local Development

```bash
go build -o terraform-provider-cryptkeeper .
go test -race ./...
```
