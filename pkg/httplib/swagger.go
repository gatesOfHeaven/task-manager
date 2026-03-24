package httplib

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"task-manager/pkg/dblib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
	"gopkg.in/yaml.v3"
)

var OpenAPI *openapi3.T

func InitOpenAPI() {
	OpenAPI = &openapi3.T{
		OpenAPI: "3.0.3",
		Info: &openapi3.Info{
			Title:       "StackView API",
			Description: "REST API for a project management platform with GitLab integration",
			Version:     "1.0.0",
		},
		Paths: &openapi3.Paths{},
		Components: &openapi3.Components{
			SecuritySchemes: openapi3.SecuritySchemes{
				"BearerAuth": &openapi3.SecuritySchemeRef{
					Value: &openapi3.SecurityScheme{
						Type:         "http",
						Scheme:       "bearer",
						BearerFormat: "JWT",
						Description:  "JWT access token issued by POST /api/v1/auth/login",
					},
				},
			},
		},
	}
}

func GenerateSwaggerEndpoint[P, Q, B, H, R any](path, method, summary string) *openapi3.Operation {
	op := &openapi3.Operation{
		OperationID: operationID(method, path),
		Summary:     summary,
		Parameters:  openapi3.NewParameters(),
		Responses:   openapi3.NewResponses(),
	}

	addParamsFromStruct[P](op, "path")
	addParamsFromStruct[Q](op, "query")
	addParamsFromStruct[H](op, "header")
	addBodyFromStruct[B](op)
	addResponseFromStruct[R](op)
	OpenAPI.AddOperation(path, method, op)
	return op
}

func operationID(method, path string) string {
	cleanPath := strings.ReplaceAll(path, "/", "_")
	cleanPath = strings.ReplaceAll(cleanPath, "{", "")
	cleanPath = strings.ReplaceAll(cleanPath, "}", "")
	return fmt.Sprintf("%s_%s", strings.ToLower(method), cleanPath)
}

func addParamsFromStruct[T any](op *openapi3.Operation, location string) {
	t := reflect.TypeOf((*T)(nil)).Elem()
	if t.Kind() != reflect.Struct || t.NumField() == 0 {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		name := field.Tag.Get(location)
		if name == "" {
			continue
		}
		param := &openapi3.Parameter{
			Name:     name,
			In:       location,
			Required: strings.Contains(string(field.Tag), "required"),
			Schema:   openapi3.NewSchemaRef("", schemaFromType(field.Type)),
		}
		op.AddParameter(param)
	}
}

func addBodyFromStruct[T any](op *openapi3.Operation) {
	t := reflect.TypeOf((*T)(nil)).Elem()
	if t.Kind() != reflect.Struct || t.NumField() == 0 {
		return
	}
	op.RequestBody = &openapi3.RequestBodyRef{
		Value: &openapi3.RequestBody{
			Required: true,
			Content:  openapi3.NewContentWithJSONSchemaRef(openapi3.NewSchemaRef("", schemaFromStruct(t))),
		},
	}
}

func addResponseFromStruct[R any](op *openapi3.Operation) {
	t := reflect.TypeOf((*Response[R])(nil)).Elem()
	if t.Kind() != reflect.Struct {
		return
	}
	schema := schemaFromStruct(t)
	op.Responses.Set("200", &openapi3.ResponseRef{
		Value: &openapi3.Response{
			Description: strPtr(http.StatusText(http.StatusOK)),
			Content: openapi3.NewContentWithJSONSchemaRef(
				openapi3.NewSchemaRef("", schema),
			),
		},
	})
}

func schemaFromStruct(t reflect.Type) *openapi3.Schema {
	s := openapi3.NewObjectSchema()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		jsonName := f.Tag.Get("json")
		if jsonName == "" {
			jsonName = strings.ToLower(f.Name)
		}
		s.Properties[jsonName] = openapi3.NewSchemaRef("", schemaFromType(f.Type))
	}
	return s
}

func schemaFromType(t reflect.Type) *openapi3.Schema {
	// Dereference pointer.
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.String:
		return openapi3.NewStringSchema()
	case reflect.Bool:
		return openapi3.NewBoolSchema()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return openapi3.NewIntegerSchema()
	case reflect.Float32, reflect.Float64:
		return openapi3.NewFloat64Schema()
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return openapi3.NewBytesSchema() // []byte
		}
		return openapi3.NewArraySchema().WithItems(schemaFromType(t.Elem()))
	case reflect.Array:
		return openapi3.NewArraySchema().WithItems(schemaFromType(t.Elem()))
	case reflect.Struct:
		key := t.PkgPath() + "." + t.Name()
		if fn, ok := dblib.PostgresToSwaggerTypeMapping[key]; ok {
			return fn()
		}
		return schemaFromStruct(t)
	default:
		return openapi3.NewStringSchema()
	}
}

func strPtr(s string) *string { return &s }

func SwaggerJSONHandler(ctx *fasthttp.RequestCtx) {
	data, err := json.MarshalIndent(OpenAPI, "", "  ")
	if err != nil {
		ctx.SetStatusCode(http.StatusInternalServerError)
		ctx.SetBodyString(err.Error())
		return
	}
	ctx.Response.Header.Set(fasthttp.HeaderContentType, "application/json")
	ctx.SetBody(data)
}

func SwaggerYAMLHandler(ctx *fasthttp.RequestCtx) {
	data, err := yaml.Marshal(OpenAPI)
	if err != nil {
		ctx.SetStatusCode(http.StatusInternalServerError)
		ctx.SetBodyString(err.Error())
		return
	}
	ctx.Response.Header.Set(fasthttp.HeaderContentType, "application/x-yaml")
	ctx.SetBody(data)
}

func SwaggerUIHandler(ctx *fasthttp.RequestCtx) {
	html := `<!DOCTYPE html>
<html>
  <head>
    <title>StackView API</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"/>
    <style>body{margin:0}</style>
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
      SwaggerUIBundle({ url: '/openapi.json', dom_id: '#swagger-ui' });
    </script>
  </body>
</html>`
	ctx.Response.Header.Set("Content-Type", "text/html; charset=utf-8")
	ctx.SetBodyString(html)
}