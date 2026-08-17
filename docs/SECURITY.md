Security Guidance

- Authentication: All endpoints require X-API-Key. Rotate and scope keys. Avoid using the default key in production.
- Transport: Deploy behind TLS termination; do not expose plaintext HTTP in untrusted networks.
- CORS: Restrict CORS origins to known dashboards. Do not use wildcard in production.
- Input Validation: Only documented fields are accepted for events. Consider schema validation for strict deployments.
- Database: Use least-privilege DB credentials. Enable at-rest encryption where possible.
- Logging: Avoid logging sensitive payloads (e.g., IPs if privacy constrained). Redact keys.
- Rate Limiting: Add rate limiting or WAF when exposing ingestion endpoints on public networks.
- Detector Tuning: Thresholds may surface noisy alerts; tune for your baseline and segment by environment.
- Updates: Track dependencies for CVEs. Rebuild images regularly.
