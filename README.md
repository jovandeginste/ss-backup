## Getting started

Write config file `my-config.yaml`:

```yaml
url: "${your_smartschool_url}/index.php"
backupRoot: ./backup/
username: ${your_smartschool_username}
password: "${your_smartschool_password}"
totpSecret: "${your_smartschool_totp_secret}"
```

Then run:

```bash
make build
./bin/ss-backup ./my-config.yaml
```

Or directly:

```bash
go run ./cmd/ss-backup ./my-config.yaml
```

The config file can also be passed with `--config` / `-c`.

## Steps to reproduce using cURL

You could get your session ID by logging in with your browser; these are the same steps using cURL.

Get PHPSESSID (cookie), generationTime & token (input form):

```bash
your_smartschool_url=https://...

curl -sSLfv "${your_smartschool_url}/login" 2>&1 | grep -w -e PHPSESSID -e input
```

Post a login using above parameters and your credentials; this returns a new PHPSESSID which you should keep:

```bash
username=...
password=...
PHPSESSID=...
_generationTime=...
_token=...

curl "${your_smartschool_url}/login" \
  -sSfv \
  -X POST \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  -H "Cookie: PHPSESSID=${PHPSESSID}" \
  --data-raw "login_form%5B_username%5D=${username}&login_form%5B_password%5D=${password}&login_form%5B_generationTime%5D=${_generationTime}&login_form%5B_token%5D=${_token}" \
  2>&1 | grep -w -e PHPSESSID
```

Post a 2FA login using the last PHPSESSID:

```bash
totp=...

curl "${your_smartschool_url}/2fa/api/v1/google-authenticator" \
  -X POST \
  -H 'Content-Type: application/json' \
  -H "Cookie: PHPSESSID=${PHPSESSID}" \
  --data '{"google2fa":"'"${totp}"'"}'
```

