package smartschool

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/go-retryablehttp"
	"golang.org/x/net/html"
)

type loginParameters struct {
	generationTime string
	token          string
}

var ErrLoginFailed = errors.New("could not log in")

func (ss *SmartSchoolClient) Login() error {
	lp, err := ss.getLoginParameters()
	if err != nil {
		return err
	}

	ss.logger.Debug("Login parameters", "parameters", lp)

	if err := ss.doLogin(lp); err != nil {
		return err
	}

	if err := ss.doTOTP(); err != nil {
		return err
	}

	return nil
}

// Retrieve PHPSESSID (cookie) and generationTime & token (input on login form)
func (ss *SmartSchoolClient) getLoginParameters() (*loginParameters, error) {
	loginURL := ss.urlFor("/login")

	req, err := retryablehttp.NewRequest(http.MethodGet, loginURL.String(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", ss.UserAgent)

	resp, err := ss.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	sessID := getSessionID(resp.Cookies())
	if sessID == nil {
		return nil, fmt.Errorf("%w: no session ID cookie", ErrLoginFailed)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	generationTime, token := getFormValues(body)
	if generationTime == "" || token == "" {
		return nil, fmt.Errorf("%w: no login form", ErrLoginFailed)
	}

	ss.SessionID = sessID

	lp := loginParameters{
		generationTime: generationTime,
		token:          token,
	}

	return &lp, nil
}

// Retrieve a new PHPSESSID by performing a login
func (ss *SmartSchoolClient) doLogin(lp *loginParameters) error {
	loginURL := ss.urlFor("/login")
	request := url.Values{
		"login_form[_username]":       []string{ss.Username},
		"login_form[_password]":       []string{ss.Password},
		"login_form[_generationTime]": []string{lp.generationTime},
		"login_form[_token]":          []string{lp.token},
	}
	postBody := strings.NewReader(request.Encode())

	req, err := retryablehttp.NewRequest("POST", loginURL.String(), postBody)
	if err != nil {
		return err
	}

	req.AddCookie(ss.SessionID)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", ss.UserAgent)

	ss.client.HTTPClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	defer func() {
		ss.client.HTTPClient.CheckRedirect = nil
	}()

	resp, err := ss.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	sessID := getSessionID(resp.Cookies())
	if sessID == nil {
		return fmt.Errorf("%w: no session ID cookie", ErrLoginFailed)
	}

	ss.SessionID = sessID

	return nil
}

// Perform 2fa
func (ss *SmartSchoolClient) doTOTP() error {
	gaURL := ss.urlFor("/2fa/api/v1/google-authenticator")

	otp, err := getHOTPToken(ss.TOTPSecret)
	if err != nil {
		return err
	}

	otpRequest := struct {
		Google2fa string `json:"google2fa"`
	}{Google2fa: otp}

	encReq, err := json.Marshal(&otpRequest)
	if err != nil {
		return err
	}

	postBody := bytes.NewReader(encReq)

	req, err := retryablehttp.NewRequest("POST", gaURL.String(), postBody)
	if err != nil {
		return err
	}

	req.AddCookie(ss.SessionID)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", ss.UserAgent)

	resp, err := ss.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var otpResponse struct {
		Success    bool   `json:"success"`
		RedirectTo string `json:"redirectTo"`
	}

	if err := json.Unmarshal(body, &otpResponse); err != nil {
		return err
	}

	if !otpResponse.Success {
		return fmt.Errorf("%w: no success on OTP", ErrLoginFailed)
	}

	return nil
}

func getFormValues(body []byte) (string, string) {
	var generationTime, token string

	tkn := html.NewTokenizer(bytes.NewReader(body))

	for {
		tt := tkn.Next()
		if tt == html.ErrorToken {
			return generationTime, token
		}

		t := tkn.Token()
		if t.Data == "input" {
			m := getAttrMap(t.Attr)

			if n, ok := m["name"]; ok {
				switch n {
				case "login_form[_generationTime]":
					generationTime = m["value"]
				case "login_form[_token]":
					token = m["value"]
				}
			}
		}
	}
}

func getAttrMap(attributes []html.Attribute) map[string]string {
	res := map[string]string{}

	for _, a := range attributes {
		res[a.Key] = a.Val
	}

	return res
}

func getSessionID(cookies []*http.Cookie) *http.Cookie {
	if len(cookies) == 0 {
		return nil
	}

	for _, c := range cookies {
		if c.Name == "PHPSESSID" {
			return c
		}
	}

	return nil
}
