package proxy

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
)

type InterceptAction string

const (
	ActionForward InterceptAction = "forward"
	ActionDrop    InterceptAction = "drop"
	ActionPause   InterceptAction = "pause"
)

type Interceptor struct {
	req    *http.Request
	action InterceptAction
}

func NewInterceptor(req *http.Request) *Interceptor {
	return &Interceptor{
		req:    req,
		action: ActionPause,
	}
}

func (i *Interceptor) Drop() {
	i.action = ActionDrop
}

func (i *Interceptor) Forward() {
	i.action = ActionForward
}

func (i *Interceptor) Pause() {
	i.action = ActionPause
}

func (i *Interceptor) ModifyHeader(name string, value string) {
	i.req.Header.Set(name, value)
}

func (i *Interceptor) ModifyMethod(method string) {
	i.req.Method = method
}

func (i *Interceptor) ModifyURL(rawURL string) error {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	i.req.URL = parsedURL
	return nil
}

func (i *Interceptor) ModifyBody(body []byte) {
	newBody := io.NopCloser(bytes.NewReader(body))
	i.req.Body = newBody
	i.req.ContentLength = int64(len(body))
}
