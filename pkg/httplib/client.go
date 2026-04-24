package httplib

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
	"task-manager/pkg/loglib"

	"github.com/valyala/fasthttp"
)

type Client[T any] struct {
	URI         string
	Method      string
	Headers     map[string]string
	QueryParams map[string]string
	Body        any
}

func (c Client[T]) Do() (Response[T], error) {
	client := &fasthttp.Client{}
	req := fasthttp.AcquireRequest()
	res := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(res)

	req.SetRequestURI(c.URI)
	req.Header.SetMethod(c.Method)
	for k, v := range c.Headers {
		req.Header.Set(k, v)
	}

	var body []byte
	var err error
	switch contentType := c.Headers["Content-Type"]; contentType {
	case "application/json":
		body, err = json.Marshal(c.Body)
	case "application/x-www-form-urlencoded":
		args := fasthttp.AcquireArgs()
		defer fasthttp.ReleaseArgs(args)
		for k, v := range c.Body.(map[string]string) {
			args.Add(k, v)
		}
		body = args.QueryString()
	case "application/xml", "text/xml":
		body, err = xml.Marshal(c.Body)
	}
	if err != nil {
		return Response[T]{}, err
	}

	req.SetBody(body)
	requestErr := client.Do(req, res)

	resContentType := string(res.Header.Peek("Content-Type"))
	statusCode := res.StatusCode()
	loglib.Logger.Debug().
		Str("curl", c.asCURL()).
		Int("statusCode", statusCode).
		Bytes("responseBody", res.Body()).
		Bytes("responseHeaders", res.Header.Header()).
		Err(requestErr).
		Msg("HTTP request completed")
	if requestErr != nil {
		return Response[T]{StatusCode: statusCode}, requestErr
	}

	var responseData T
	switch {
	case strings.HasPrefix(resContentType, "application/json"):
		err = json.Unmarshal(res.Body(), &responseData)
	case strings.HasPrefix(resContentType, "application/xml"), strings.HasPrefix(resContentType, "text/xml"):
		err = xml.Unmarshal(res.Body(), &responseData)
	}
	if err != nil {
		return Response[T]{StatusCode: statusCode}, err
	}

	response := Response[T]{
		StatusCode: statusCode,
		Message: ResponseMessage{
			Code: "success",
			Text: "Request successful",
		},
		Data: responseData,
	}
	if response.IsError() {
		eventType := loglib.Logger.Error()
		if response.IsClientError() {
			eventType = loglib.Logger.Warn()
		}
		eventType.
			Str("curl", c.asCURL()).
			Int("statusCode", statusCode).
			Bytes("responseBody", res.Body()).
			Bytes("responseHeaders", res.Header.Header()).
			Msg("HTTP request completed with error status")
		err = fmt.Errorf("HTTP request failed with status code %d: %s", statusCode, string(res.Body()))
	}
	return response, err
}

func DoRaw(method, uri string, headers map[string]string) (string, int, error) {
	client := &fasthttp.Client{}
	req := fasthttp.AcquireRequest()
	res := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(res)

	req.SetRequestURI(uri)
	req.Header.SetMethod(method)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	requestErr := client.Do(req, res)
	statusCode := res.StatusCode()

	loglib.Logger.Debug().
		Str("curl", fmt.Sprintf("curl -X '%s' '%s'", method, uri)).
		Int("statusCode", statusCode).
		Bytes("responseBody", res.Body()).
		Bytes("responseHeaders", res.Header.Header()).
		Err(requestErr).
		Msg("HTTP raw request completed")

	if requestErr != nil {
		return "", statusCode, requestErr
	}

	if statusCode >= 400 {
		return "", statusCode, fmt.Errorf("HTTP request failed with status code %d: %s", statusCode, string(res.Body()))
	}

	return string(res.Body()), statusCode, nil
}

func (c Client[T]) asCURL() string {
	cmd := fmt.Sprintf("curl -X '%s' '%s'", c.Method, c.URI)
	for k, v := range c.Headers {
		cmd += fmt.Sprintf(" \\\n  -H \"%s: %s\"", k, v)
	}

	for k, v := range c.QueryParams {
		if !strings.Contains(c.URI, "?") {
			c.URI += "?"
		} else {
			c.URI += "&"
		}
		c.URI += fmt.Sprintf("%s=%s", k, v)
	}
	cmd += fmt.Sprintf(" \\\n  %s", c.URI)

	if c.Body != nil {
		switch c.Headers["Content-Type"] {
		case "application/json":
			body, _ := json.Marshal(c.Body)
			cmd += fmt.Sprintf(" \\\n  -d '%s'", string(body))
		case "application/x-www-form-urlencoded":
			args := fasthttp.AcquireArgs()
			defer fasthttp.ReleaseArgs(args)
			for k, v := range c.Body.(map[string]string) {
				args.Add(k, v)
			}
			cmd += fmt.Sprintf(" \\\n  -d '%s'", string(args.QueryString()))
		case "application/xml", "text/xml":
			body, _ := xml.Marshal(c.Body)
			cmd += fmt.Sprintf(" \\\n  -d '%s'", string(body))
		}
	}
	return cmd
}
