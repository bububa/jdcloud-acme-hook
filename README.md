# JDCloud acme.sh deploy hook

[![Go Reference](https://pkg.go.dev/badge/github.com/bububa/jdcloud-acme-hook.svg)](https://pkg.go.dev/github.com/bububa/jdcloud-acme-hook)
[![Go](https://github.com/bububa/jdcloud-acme-hook/actions/workflows/go.yml/badge.svg)](https://github.com/bububa/jdcloud-acme-hook/actions/workflows/go.yml)
[![goreleaser](https://github.com/bububa/jdcloud-acme-hook/actions/workflows/goreleaser.yml/badge.svg)](https://github.com/bububa/jdcloud-acme-hook/actions/workflows/goreleaser.yml)
[![GitHub go.mod Go version of a Go module](https://img.shields.io/github/go-mod/go-version/bububa/jdcloud-acme-hook.svg)](https://github.com/bububa/jdcloud-acme-hook)
[![GoReportCard](https://goreportcard.com/badge/github.com/bububa/jdcloud-acme-hook)](https://goreportcard.com/report/github.com/bububa/jdcloud-acme-hook)
[![GitHub license](https://img.shields.io/github/license/bububa/jdcloud-acme-hook.svg)](https://github.com/bububa/jdcloud-acme-hook/blob/master/LICENSE)
[![GitHub release](https://img.shields.io/github/release/bububa/jdcloud-acme-hook.svg)](https://GitHub.com/bububa/jdcloud-acme-hook/releases/)

## Issue domain with acme.sh

```bash
acme.sh --issue -d example.com -d *.example.com --dns dns_jd --keylength 2048
```

## Configuration

Create `/etc/jdcloud-acme-hook.toml` with your JD Cloud credentials. You can configure multiple accounts:

```toml
[[Accounts]]
Name="my-account-name"  # Replace with your account identifier

[Accounts.CDN]
AK="YOUR_ACCESS_KEY_HERE"      # Replace with your actual access key
SK="YOUR_SECRET_KEY_HERE"      # Replace with your actual secret key
Region="cn-north-1"            # Specify your region
```

You can configure multiple accounts by adding additional `[[Accounts]]` sections.
Currently only CDN service is supported and will only be used if configured.

⚠️ **Security Warning**: Never commit real credentials to version control. Store this file securely with appropriate permissions (e.g., `chmod 600 /etc/jdcloud-acme-hook.toml`).

## Deploy script

Create `~/.acme.sh/deploy/jdcloud_acme_hook.sh`:

```bash
#!/bin/bash

# acme.sh automatically calls functions ending with _deploy
jdcloud_acme_hook_deploy() {
  # 1. Define paths
  # $domain is the current domain provided by acme.sh (example.com)
  # $CERT_HOME is the acme.sh installation root directory (usually /root/.acme.sh)

  REAL_FULLCHAIN="$CERT_HOME/$domain/fullchain.cer"
  REAL_KEY="$CERT_HOME/$domain/$domain.key"

  # 2. Print debug info to ensure we can see the paths in logs
  _info "Resolved FULLCHAIN_PATH: $REAL_FULLCHAIN"
  _info "Resolved CERT_KEY_PATH: $REAL_KEY"

  # 3. Verify that files actually exist
  if [ ! -f "$REAL_FULLCHAIN" ] || [ ! -f "$REAL_KEY" ]; then
    _err "Critical Error: Certificate files not found in RSA directory!"
    return 1
  fi

  # 4. Explicitly export variables so the Go subprocess can read them
  export CERT_KEY_PATH="$REAL_KEY"
  export FULLCHAIN_PATH="$REAL_FULLCHAIN"
  export CERT_DOMAIN="$domain" # acme.sh's internal domain variable is $domain

  _info "Starting upload to JD Cloud services (CDN)..."
  /usr/local/bin/jdcloud-acme-hook -c /etc/jdcloud-acme-hook.toml certificate
  if [ $? -eq 0 ]; then
    _info "JDCloud Certificate Deployment Success."
    return 0
  else
    _err "JDCloud Certificate Deployment Failed."
    return 1
  fi
}
```

Make sure the script is executable:

```bash
chmod +x ~/.acme.sh/deploy/jdcloud_acme_hook.sh
```

## Deploy command

```bash
acme.sh --deploy -d example.com --deploy-hook jdcloud_acme_hook
```

## Command-line usage

You can also run the tool directly to update certificates:

```bash
jdcloud-acme-hook -c /etc/jdcloud-acme-hook.toml certificate
```

This will:

1. Load certificate information from environment variables (`CERT_KEY_PATH`, `FULLCHAIN_PATH`, `CERT_DOMAIN`)
2. Deploy the certificate to CDN domains if CDN configuration is present

## Services supported

This hook currently supports deploying certificates to:

- **CDN**: Content Delivery Network SSL certificates

The service will automatically determine which services to deploy to based on your configuration file.
Currently only CDN service is implemented.

## Troubleshooting

### Common Issues

1. **Permission denied errors**
   - Ensure your configuration file has proper permissions: `chmod 600 /etc/jdcloud-acme-hook.toml`
   - Verify that the jdcloud-acme-hook binary is executable: `chmod +x /usr/local/bin/jdcloud-acme-hook`

2. **Invalid credentials errors**
   - Double-check your Access Key (AK) and Secret Key (SK) are correct
   - Verify the region is properly set for each service
   - Ensure your JD Cloud account has necessary permissions for each service

3. **Certificate not found errors**
   - Verify that the environment variables `CERT_KEY_PATH`, `FULLCHAIN_PATH`, and `CERT_DOMAIN` are properly set
   - Check that acme.sh generates certificate files in the expected location

4. **Service-specific deployment failures**
   - CDN service requires domain to be registered with JD Cloud CDN
   - Verify that the domain is properly registered with CDN service

### Debugging Tips

- Enable detailed logging by setting the `SLOG_LEVEL` environment variable to `debug`
- Check the JD Cloud console to confirm successful certificate uploads
- Verify service-specific configurations (domain binding, listeners, etc.) are properly set up in JD Cloud console
