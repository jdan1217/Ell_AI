package proxy

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync"
)

type InterceptAction string

const (
	ActionForward InterceptAction = "forward"
	ActionDrop    InterceptAction = "drop"
	ActionPause   InterceptAction = "pause"
)

type Interceptor struct {
	req          *http.Request
	action       InterceptAction
	decisionChan chan InterceptAction
	decisionOnce sync.Once
}

func NewInterceptor(req *http.Request) *Interceptor {
	newDecisionChan := make(chan InterceptAction, 1)
	return &Interceptor{
		req:          req,
		action:       ActionPause,
		decisionChan: newDecisionChan,
	}
}

func (i *Interceptor) Drop() error {
	return i.SetDecision(ActionDrop)
}

func (i *Interceptor) Forward() error {
	return i.SetDecision(ActionForward)
}

func (i *Interceptor) Pause() InterceptAction {
	decision := <-i.decisionChan
	i.action = decision
	return decision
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

func (i *Interceptor) SetDecision(action InterceptAction) error {
	if action != ActionDrop && action != ActionForward {
		return errors.New("Invalid decision Option")
	}
	submitted := false
	i.decisionOnce.Do(func() {
		i.decisionChan <- action
		submitted = true
	})
	if !submitted {
		return errors.New("Decision already submitted")
	}

	return nil
}
