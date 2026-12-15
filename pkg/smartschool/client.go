package smartschool

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gosimple/slug"
	"github.com/hashicorp/go-retryablehttp"
)

type SmartSchoolClientConfig struct {
	URL        string `mapstructure:"url"`
	Username   string `mapstructure:"username"`
	Password   string `mapstructure:"password"`
	TOTPSecret string `mapstructure:"totpSecret"`
	UserAgent  string `mapstructure:"userAgent"`
	BackupRoot string `mapstructure:"backupRoot"`
	Albums     bool   `mapstructure:"albums"`
	Results    bool   `mapstructure:"results"`
	Messages   bool   `mapstructure:"messages"`
	Debug      bool   `mapstructure:"debug"`
	StopEarly  bool   `mapstructure:"stopEarly"`
}

type SmartSchoolClient struct {
	SmartSchoolClientConfig

	SessionID *http.Cookie
	url       *url.URL
	client    *retryablehttp.Client
	logger    *slog.Logger
}

type SmartSchoolModule url.Values

func (d SmartSchoolModule) Values() url.Values {
	return url.Values(d)
}

var (
	ErrURLMissing         = errors.New("no URL in config file")
	ErrCredentialsMissing = errors.New("credentials missing in config file")
)

func NewSmartSchoolClient(config SmartSchoolClientConfig) (*SmartSchoolClient, error) {
	slug.Lowercase = false

	if config.Username == "" {
		return nil, fmt.Errorf("%w: username", ErrCredentialsMissing)
	}

	if config.Password == "" {
		return nil, fmt.Errorf("%w: password", ErrCredentialsMissing)
	}

	if config.TOTPSecret == "" {
		return nil, fmt.Errorf("%w: TOTP secret", ErrCredentialsMissing)
	}

	ss := SmartSchoolClient{
		SmartSchoolClientConfig: config,
	}

	if err := ss.initURL(config.URL); err != nil {
		return nil, err
	}

	ss.initClient()
	ss.initLogger()

	return &ss, nil
}

func (ss *SmartSchoolClient) Run() error {
	if err := ss.Login(); err != nil {
		return err
	}

	f := []func() error{
		ss.BackupMessages,
		ss.BackupResults,
		ss.BackupAlbums,
	}

	for _, fn := range f {
		if err := fn(); err != nil {
			ss.logger.Warn("Backup failed", "error", err)
		}
	}

	return nil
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
	level := slog.LevelInfo
	if ss.Debug {
		level = slog.LevelDebug
	}

	ss.logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	ss.client.Logger = slog.NewLogLogger(ss.logger.Handler(), slog.LevelDebug)

	ss.client.RequestLogHook = func(_ retryablehttp.Logger, req *http.Request, attempt int) {
		ss.logger.Debug("Sending request", "url", req.URL.String(), "attempt", attempt)
	}
}

func (ss *SmartSchoolClient) initClient() {
	ss.client = retryablehttp.NewClient()
}

func (ss *SmartSchoolClient) DoPost(dispatcher SmartSchoolModule, request *Request) (*ServerResponse, error) {
	req, err := ss.buildModuleRequest("POST", dispatcher, request)
	if err != nil {
		return nil, err
	}

	body, err := ss.doRequest(req)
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
	req, err := ss.buildModuleRequest(http.MethodGet, dispatcher, request)
	if err != nil {
		return nil, err
	}

	return ss.doRequest(req)
}

func (ss *SmartSchoolClient) doRequest(req *retryablehttp.Request) ([]byte, error) {
	resp, err := ss.client.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	return io.ReadAll(resp.Body)
}

func (ss *SmartSchoolClient) get(path string, query url.Values) ([]byte, error) {
	req, err := ss.buildRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}

	return ss.doRequest(req)
}

func getJSON[T any](ss *SmartSchoolClient, path string, query url.Values) (T, error) {
	var result T

	body, err := ss.get(path, query)
	if err != nil {
		return result, err
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return result, err
	}

	return result, nil
}

func (ss *SmartSchoolClient) urlFor(path string) *url.URL {
	path = strings.TrimPrefix(path, ss.url.String())
	return ss.url.ResolveReference(&url.URL{Path: path})
}

func (ss *SmartSchoolClient) buildRequest(method, path string, query url.Values, request *Request) (*retryablehttp.Request, error) {
	fullURL := ss.urlFor(path)
	fullURL.RawQuery = query.Encode()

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

func (ss *SmartSchoolClient) buildModuleRequest(method string, dispatcher SmartSchoolModule, request *Request) (*retryablehttp.Request, error) {
	return ss.buildRequest(method, "/index.php", dispatcher.Values(), request)
}

func (ss *SmartSchoolClient) Fetch(m ServerResponseAttachmentListAttachment) ([]byte, error) {
	module := DownloadSmartSchoolModule(m.FileID)

	return ss.DoGet(module, nil)
}
