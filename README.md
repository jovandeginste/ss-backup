```bash
curl -sSLfv "${your_smartschool_url}/login" 2>&1 | grep -w -e PHPSESSID -e input
```

-> Shows PHPSESSID, generationTime & token

```bash
curl "${your_smartschool_url}/login" \
  -sSLf \
  -X POST \
  -H "Cookie: PHPSESSID=${PHPSESSID}" \
  --data "login_form[_username]=${username}&login_form[_password]=${password}&login_form[_generationTime]=${generationTime}&login_form[_token]=${token}"
```

```bash
curl "${your_smartschool_url}/2fa/api/v1/google-authenticator" \
  -sSLf \
  -X POST \
  -H 'Content-Type: application/json' \
  -H "Cookie: PHPSESSID=${PHPSESSID}" \
  --data '{"google2fa":"'"${totp}"'"}'
```

Write config file `my-config.yaml`:

```yaml
url: "${your_smartschool_url}/index.php"
sessionID: ${PHPSESSID}
backupRoot: ./backup/
```

Then run:

```bash
# Attention: no file extension!
go run . my-config
```
