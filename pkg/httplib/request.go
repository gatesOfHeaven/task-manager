package httplib

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"task-manager/pkg"
	"task-manager/pkg/loglib"

	"github.com/go-playground/validator/v10"
	"github.com/valyala/fasthttp"
)

type FieldError struct {
	Location string `json:"location"`
	Code     string `json:"code"`
	Text     string `json:"text"`
}

type Request[P any, Q any, B any, H any] struct {
	Ctx         *fasthttp.RequestCtx
	PathParams  P
	QueryParams Q
	Body        B
	Headers     H
}

var validate = validator.New()

func NewRequest[P any, Q any, B any, H any](ctx *fasthttp.RequestCtx) (*Request[P, Q, B, H], bool) {
	r := &Request[P, Q, B, H]{Ctx: ctx}
	var errs []FieldError

	errs = append(errs, r.bindBody()...)
	errs = append(errs, r.bindPath()...)
	errs = append(errs, r.bindQuery()...)
	errs = append(errs, r.bindHeaders()...)
	errs = append(errs, r.bindCookies()...)

	if len(errs) > 0 {
		loglib.Logger.Debug().Interface("errors", errs).Msg("Validation errors in request")
		Response[[]FieldError]{
			StatusCode: http.StatusUnprocessableEntity,
			Message: ResponseMessage{
				Code: "validation-error",
				Text: "There were validation errors",
			},
			Data: errs,
		}.Send(r.Ctx)
	}
	return r, len(errs) == 0
}

func (r *Request[P, Q, B, H]) bindBody() []FieldError {
	var errs []FieldError
	if reflect.TypeOf(r.Body) == reflect.TypeFor[pkg.None]() {
		return nil
	}

	body := r.Ctx.PostBody()
	if len(body) == 0 {
		return nil
	}

	if err := json.Unmarshal(body, &r.Body); err != nil {
		return append(errs, FieldError{
			Location: "request.body",
			Code:     "validation.error.body",
			Text:     err.Error(),
		})
	}

	validationErrs := validateByTag(r.Body, "json")
	errs = append(errs, validationErrs...)
	return errs
}

func (r *Request[P, Q, B, H]) bindPath() []FieldError {
	var errs []FieldError
	v := reflect.ValueOf(&r.PathParams).Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("path")
		if tag == "" {
			continue
		}

		raw := r.Ctx.UserValue(tag)
		if raw == nil {
			continue
		}
		val := fmt.Sprintf("%v", raw)

		switch field.Type.Kind() {
		case reflect.String:
			v.Field(i).SetString(val)
		case reflect.Int:
			iVal, err := strconv.Atoi(val)
			if err != nil {
				errs = append(errs, FieldError{
					Location: fmt.Sprintf("request.path.%s", tag),
					Code:     "validation.error.integer",
					Text:     err.Error(),
				})
				continue
			}
			v.Field(i).SetInt(int64(iVal))
		}
	}

	validationErrs := validateByTag(r.PathParams, "path")
	errs = append(errs, validationErrs...)
	return errs
}

func (r *Request[P, Q, B, H]) bindQuery() []FieldError {
	var errs []FieldError
	values, err := url.ParseQuery(string(r.Ctx.URI().QueryString()))
	if err != nil {
		errs = append(errs, FieldError{
			Location: "request.query",
			Code:     "validation.error.query",
			Text:     err.Error(),
		})
		return errs
	}

	v := reflect.ValueOf(&r.QueryParams).Elem()
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		tag := field.Tag.Get("query")
		if tag == "" {
			continue
		}
		val := values.Get(tag)
		if val == "" {
			continue
		}
		switch field.Type.Kind() {
		case reflect.String:
			v.Field(i).SetString(val)
		case reflect.Int:
			iVal, err := strconv.Atoi(val)
			if err != nil {
				errs = append(errs, FieldError{
					Location: fmt.Sprintf("request.query.%s", tag),
					Code:     "validation.query.integer",
					Text:     err.Error(),
				})
				continue
			}
			v.Field(i).SetInt(int64(iVal))
		case reflect.Bool:
			valLower := strings.ToLower(val)
			v.Field(i).SetBool(valLower == "true" || valLower == "1" || valLower == "yes" || valLower == "on")
		}
	}

	validationErrs := validateByTag(r.QueryParams, "query")
	errs = append(errs, validationErrs...)
	return errs
}

func (r *Request[P, Q, B, H]) bindHeaders() []FieldError {
	var errs []FieldError
	headerStruct := reflect.ValueOf(&r.Headers).Elem()
	if headerStruct.Kind() != reflect.Struct {
		return nil
	}

	for i := 0; i < headerStruct.NumField(); i++ {
		field := headerStruct.Type().Field(i)
		tag := field.Tag.Get("header")
		if tag == "" {
			continue
		}
		val := string(r.Ctx.Request.Header.Peek(tag))
		headerStruct.Field(i).SetString(val)
	}

	validationErrs := validateByTag(r.Headers, "header")
	errs = append(errs, validationErrs...)
	return errs
}

func (r *Request[P, Q, B, H]) bindCookies() []FieldError {
	var errs []FieldError

	v := reflect.ValueOf(&r.Headers).Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("cookie")
		if tag == "" {
			continue
		}

		val := string(r.Ctx.Request.Header.Cookie(tag))
		if val == "" {
			continue
		}

		switch field.Type.Kind() {
		case reflect.String:
			v.Field(i).SetString(val)
		case reflect.Int:
			iVal, err := strconv.Atoi(val)
			if err != nil {
				errs = append(errs, FieldError{
					Location: fmt.Sprintf("request.cookies.%s", tag),
					Code:     "validation.cookie.integer",
					Text:     err.Error(),
				})
				continue
			}
			v.Field(i).SetInt(int64(iVal))
		}
	}

	errs = append(errs, validateByTag(r.Headers, "cookie")...)
	return errs
}

func validateByTag(data any, tag string) []FieldError {
	var errs []FieldError

	v := reflect.ValueOf(data)
	t := reflect.TypeOf(data)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
		t = t.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Tag.Get(tag) == "" {
			continue
		}

		err := validate.Var(v.Field(i).Interface(), field.Tag.Get("validate"))
		if err != nil {
			for _, e := range err.(validator.ValidationErrors) {
				errs = append(errs, FieldError{
					Location: fmt.Sprintf("request.%s.%s", tag, strings.ToLower(field.Name)),
					Code:     fmt.Sprintf("validation.error.%s", e.Tag()),
					Text:     e.Error(),
				})
			}
		}
	}

	return errs
}
