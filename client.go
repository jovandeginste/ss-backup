package main

import (
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/sirupsen/logrus"
)

type SmartSchoolClientConfig struct {
	URL        string
	Username   string
	Password   string
	TOTPSecret string
	UserAgent  string
	BackupRoot string
	Debug      bool
	StopEarly  bool
}

type SmartSchoolClient struct {
	BackupRoot string
	Username   string
	Password   string
	TOTPSecret string
	UserAgent  string
	StopEarly  bool

	SessionID *http.Cookie
	url       *url.URL
	client    *retryablehttp.Client
	logger    *logrus.Logger
}

type SmartSchoolModule url.Values

func (d SmartSchoolModule) Encode() string {
	return url.Values(d).Encode()
}

const (
	DefaultBackupDir = "./tmp/"
	DefaultUserAgent = "Mozilla/5.0 (X11; Fedora; Linux x86_64; rv:94.0) Gecko/20100101 Firefox/94.0"
)

var (
	ErrURLMissing         = errors.New("no URL in config file")
	ErrCredentialsMissing = errors.New("credentials missing in config file")
)

func NewSmartSchoolClient(config SmartSchoolClientConfig) (*SmartSchoolClient, error) {
	if config.Username == "" {
		return nil, fmt.Errorf("%w: username", ErrCredentialsMissing)
	}

	if config.Password == "" {
		return nil, fmt.Errorf("%w: password", ErrCredentialsMissing)
	}

	if config.TOTPSecret == "" {
		return nil, fmt.Errorf("%w: TOTP secret", ErrCredentialsMissing)
	}

	userAgent := config.UserAgent
	if userAgent == "" {
		userAgent = DefaultUserAgent
	}

	root := config.BackupRoot
	if root == "" {
		root = DefaultBackupDir
	}

	ss := SmartSchoolClient{
		Username:   config.Username,
		Password:   config.Password,
		TOTPSecret: config.TOTPSecret,
		UserAgent:  userAgent,
		BackupRoot: root,
		StopEarly:  config.StopEarly,
	}

	if err := ss.initURL(config.URL); err != nil {
		return nil, err
	}

	ss.initClient()
	ss.initLogger()

	if config.Debug {
		ss.EnableDebug()
	}

	return &ss, nil
}

func (ss *SmartSchoolClient) EnableDebug() {
	ss.logger.SetLevel(logrus.DebugLevel)
}

func (ss *SmartSchoolClient) initURL(u string) error {
	if u == "" {
		return ErrURLMissing
	}

	parsedURL, err := url.Parse(u)
	if err != nil {
		return err
	}

	ss.url = parsedURL

	return nil
}

func (ss *SmartSchoolClient) initLogger() {
	ss.logger = logrus.New()
}

func (ss *SmartSchoolClient) initClient() {
	ss.client = retryablehttp.NewClient()
	ss.client.Logger = logrus.New()
}

func (ss *SmartSchoolClient) DoPost(dispatcher SmartSchoolModule, request *Request) (*ServerResponse, error) {
	req, err := ss.buildRequest("POST", dispatcher, request)
	if err != nil {
		return nil, err
	}

	resp, err := ss.client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	sr, err := ParseServerResponse(body)
	if err != nil {
		return nil, err
	}

	if sr.IsError() {
		return nil, errors.New(sr.Response.Message)
	}

	return sr, nil
}

func (ss *SmartSchoolClient) DoGet(dispatcher SmartSchoolModule, request *Request) ([]byte, error) {
	req, err := ss.buildRequest("GET", dispatcher, request)
	if err != nil {
		return nil, err
	}

	resp, err := ss.client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func (ss *SmartSchoolClient) buildRequest(method string, dispatcher SmartSchoolModule, request *Request) (*retryablehttp.Request, error) {
	fullURL := ss.url
	fullURL.Path = "/index.php"
	fullURL.RawQuery = dispatcher.Encode()

	encReq := ""

	if request != nil {
		var err error

		encReq, err = request.EncodeCommand()
		if err != nil {
			return nil, err
		}
	}

	postBody := strings.NewReader(encReq)

	req, err := retryablehttp.NewRequest(method, fullURL.String(), postBody)
	if err != nil {
		return nil, err
	}

	req.AddCookie(ss.SessionID)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", ss.UserAgent)

	return req, nil
}

func (ss *SmartSchoolClient) Fetch(m ServerResponseAttachmentListAttachment) ([]byte, error) {
	module := DownloadSmartSchoolModule(m.FileID)

	return ss.DoGet(module, nil)
}

func (ss *SmartSchoolClient) GetMessage(msgID int, box Box) (*ServerResponse, error) {
	ss.logger.Infof("Fetching message ID %d@%s...", msgID, box)

	request := &Request{
		Command: []RequestCommand{
			NewShowMessageCommand(msgID, box),
			NewAttachmentListCommand(msgID, box),
		},
	}

	return ss.DoPost(MessageSmartSchoolModule(), request)
}
