## Getting started

This is not working yet; get your session ID by logging in with your browser, and copying from the cookies.

Steps (that don't work):

Get your session ID and write the config file

```bash
curl -sSLfv "${your_smartschool_url}/login" 2>&1 | grep -w -e PHPSESSID -e input
```

-> Shows PHPSESSID, generationTime & token

```bash
curl "${your_smartschool_url}/login" \
  -X POST \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  -H "Cookie: PHPSESSID=${PHPSESSID}" \
  --data-raw "login_form%5B_username%5D=${username}&login_form%5B_password%5D=${password}&login_form%5B_generationTime%5D=${_generationTime}&login_form%5B_token%5D=${_token}"
 ```

```bash
curl "${your_smartschool_url}/2fa/api/v1/google-authenticator" \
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
