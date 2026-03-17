package httplib

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"unicode"
	"unicode/utf8"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
	"gopkg.in/yaml.v3"
)

var OpenAPI *openapi3.T

func InitOpenAPI() {
	OpenAPI = &openapi3.T{
		OpenAPI: "3.0.3",
		Info: &openapi3.Info{
			Title:       "Diploma API",
			Description: "Generated automatically from schema",
			Version:     "1.0.0",
		},
		Paths: &openapi3.Paths{},
		Components: &openapi3.Components{
			SecuritySchemes: openapi3.SecuritySchemes{
				"BearerAuth": &openapi3.SecuritySchemeRef{
					Value: &openapi3.SecurityScheme{
						Type:   "http",
						Scheme: "bearer",
						BearerFormat: "JWT",
					},
				},
			},
		},
	}
}

func GenerateSwaggerEndpoint[P, Q, B, H, R any](path, method, summary string) *openapi3.Operation {
	op := &openapi3.Operation{
		OperationID: fmt.Sprintf("%s_%s", func() string {
			isASCII, hasUpper := true, false
			for i := 0; i < len(method); i++ {
				c := method[i]
				if c >= utf8.RuneSelf {
					isASCII = false
					break
				}
				hasUpper = hasUpper || ('A' <= c && c <= 'Z')
			}
			if isASCII {
				if !hasUpper {
					return method
				}
				var b   strings.Builder
				var pos int

				b.Grow(len(method))
				for i := 0; i < len(method); i++ {
					c := method[i]
					if 'A' <= c && c <= 'Z' {
						c += 'a' - 'A'
						if pos < i {
							b.WriteString(method[pos:i])
						}
						b.WriteByte(c)
						pos = i + 1
					}
				}
				if pos < len(method) {
					b.WriteString(method[pos:])
				}
				return b.String()
			}
			return strings.Map(unicode.ToLower, method)
		}(), strings.ReplaceAll(path, "/", "_")),
		Summary:    summary,
		Parameters: openapi3.NewParameters(),
		Responses:  openapi3.NewResponses(),
	}

	addParamsFromStruct[P](op, "path")
	addParamsFromStruct[Q](op, "query")
	addParamsFromStruct[H](op, "header")
	addBodyFromStruct[B](op)
	addResponseFromStruct[R](op)
	OpenAPI.AddOperation(path, method, op)
	return op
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
		schema := schemaFromType(field.Type)

		param := &openapi3.Parameter{
			Name:     name,
			In:       location,
			Required: strings.Contains(string(field.Tag), "required"),
			Schema:   openapi3.NewSchemaRef("", schema),
		}
		op.AddParameter(param)
	}
}

func addBodyFromStruct[T any](op *openapi3.Operation) {
	t := reflect.TypeOf((*T)(nil)).Elem()
	if t.Kind() != reflect.Struct || t.NumField() == 0 {
		return
	}
	schema := schemaFromStruct(t)
	op.RequestBody = &openapi3.RequestBodyRef{
		Value: &openapi3.RequestBody{
			Required: true,
			Content: openapi3.NewContentWithJSONSchemaRef(
				openapi3.NewSchemaRef("", schema),
			),
		},
	}
}

func addResponseFromStruct[T any](op *openapi3.Operation) {
	t := reflect.TypeOf((*Response[T])(nil)).Elem()
	if t.Kind() != reflect.Struct {
		return
	}
	schema := schemaFromStruct(t)
	op.Responses.Set("200", &openapi3.ResponseRef{
		Value: &openapi3.Response{
			Description: strPtr("Successful response"),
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
	switch t.Kind() {
	case reflect.String:
		return openapi3.NewStringSchema()
	case reflect.Bool:
		return openapi3.NewBoolSchema()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return openapi3.NewIntegerSchema()
	case reflect.Float32, reflect.Float64:
		return openapi3.NewFloat64Schema()
	case reflect.Slice, reflect.Array:
		return openapi3.NewArraySchema().WithItems(schemaFromType(t.Elem()))
	case reflect.Struct:
		return schemaFromStruct(t)
	default:
		return openapi3.NewStringSchema()
	}
}

func strPtr(s string) *string { return &s }

func SwaggerJSONHandler(ctx *fasthttp.RequestCtx) {
	data, err := json.MarshalIndent(OpenAPI, "", "  ")
	if err != nil {
		ctx.SetStatusCode(500)
		ctx.SetBodyString(err.Error())
		return
	}
	ctx.Response.Header.Set(fasthttp.HeaderContentType, "application/json")
	ctx.SetBody(data)
}

func SwaggerYAMLHandler(ctx *fasthttp.RequestCtx) {
	data, err := yaml.Marshal(OpenAPI)
	if err != nil {
		ctx.SetStatusCode(500)
		ctx.SetBodyString(err.Error())
		return
	}
	ctx.Response.Header.Set(fasthttp.HeaderContentType, "application/x-yaml")
	ctx.SetBody(data)
}

func SwaggerUIHandler(ctx *fasthttp.RequestCtx) {
	html := `
<!DOCTYPE html>
<html>
  <head>
    <title>Swagger UI</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
      SwaggerUIBundle({
        url: '/openapi.json',
        dom_id: '#swagger-ui'
      });
    </script>
  </body>
</html>`
	ctx.Response.Header.Set("Content-Type", "text/html; charset=utf-8")
	ctx.SetBodyString(html)
}