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
		Tags: openapi3.Tags{
			{Name: "Auth", Description: "Authentication & session management"},
			{Name: "Users", Description: "User profile, personal tasks, tags & statuses"},
			{Name: "Permissions", Description: "Available permissions catalog"},
			{Name: "Organizations", Description: "Organization CRUD, members, roles, invites, tags & statuses"},
			{Name: "Projects", Description: "Project CRUD, members, roles, repositories, sprints & tasks"},
			{Name: "Statuses", Description: "System-level statuses"},
			{Name: "GitLab", Description: "GitLab webhook receivers"},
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
		Tags:        []string{tagFromPath(path)},
		Parameters:  openapi3.NewParameters(),
		Responses:   openapi3.NewResponses(),
	}

	DocParamsFromStruct[P](op, "path")
	DocParamsFromStruct[Q](op, "query")
	DocParamsFromStruct[H](op, "header")
	docBodyFromStruct[B](op)
	docResponseFromStruct[R](op)

	OpenAPI.AddOperation(path, method, op)
	return op
}

// tagFromPath derives a swagger tag from the first meaningful path segment.
// /api/v1/organizations/... → "Organizations", /api/v1/gitlab/... → "GitLab"
func tagFromPath(path string) string {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	// skip "api" and version segment (e.g. "v1")
	for i, seg := range segments {
		if len(seg) >= 2 && seg[0] == 'v' && seg[1] >= '0' && seg[1] <= '9' {
			if i+1 < len(segments) {
				return tagName(segments[i+1])
			}
		}
	}
	if len(segments) > 0 {
		return tagName(segments[0])
	}
	return "General"
}

var tagAliases = map[string]string{
	"gitlab": "GitLab",
}

func tagName(segment string) string {
	if alias, ok := tagAliases[strings.ToLower(segment)]; ok {
		return alias
	}
	if len(segment) == 0 {
		return "General"
	}
	return strings.ToUpper(segment[:1]) + segment[1:]
}

func operationID(method, path string) string {
	cleanPath := strings.ReplaceAll(path, "/", "_")
	cleanPath = strings.ReplaceAll(cleanPath, "{", "")
	cleanPath = strings.ReplaceAll(cleanPath, "}", "")
	return fmt.Sprintf("%s_%s", strings.ToLower(method), cleanPath)
}

func DocParamsFromStruct[T any](op *openapi3.Operation, location string) {
	t := reflect.TypeFor[T]()
	if t.Kind() != reflect.Struct {
		return
	}
	walkStruct(t, op, location)
}

func walkStruct(t reflect.Type, op *openapi3.Operation, location string) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		ft := field.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}

		// embedded struct (включая *struct)
		if field.Anonymous && ft.Kind() == reflect.Struct {
			walkStruct(ft, op, location)
			continue
		}

		name := field.Tag.Get(location)
		if name == "" {
			continue
		}
		param := &openapi3.Parameter{
			Name:     name,
			In:       location,
			Required: isRequired(field),
			Schema:   openapi3.NewSchemaRef("", schemaFromType(field.Type)),
		}

		addOrReplaceParam(op, param)
	}
}

func addOrReplaceParam(op *openapi3.Operation, param *openapi3.Parameter) {
	for i, existing := range op.Parameters {
		if existing.Value.Name == param.Name && existing.Value.In == param.In {
			// override
			op.Parameters[i] = &openapi3.ParameterRef{Value: param}
			return
		}
	}
	op.AddParameter(param)
}

func isRequired(field reflect.StructField) bool {
	tag := string(field.Tag)

	// базовый вариант (можно потом улучшить под validate)
	if strings.Contains(tag, "required") {
		return true
	}

	// если json без omitempty → required
	jsonTag := field.Tag.Get("json")
	if jsonTag != "" && !strings.Contains(jsonTag, "omitempty") {
		return true
	}

	return false
}

func docBodyFromStruct[T any](op *openapi3.Operation) {
	t := reflect.TypeFor[T]()
	if t.Kind() != reflect.Struct || t.NumField() == 0 {
		return
	}
	op.RequestBody = &openapi3.RequestBodyRef{
		Value: &openapi3.RequestBody{
			Required: true,
			Content: openapi3.NewContentWithJSONSchemaRef(
				openapi3.NewSchemaRef("", schemaFromStruct(t)),
			),
		},
	}
}

func docResponseFromStruct[R any](op *openapi3.Operation) {
	t := reflect.TypeFor[Response[R]]()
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

		ft := f.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}

		// embedded struct flatten
		if f.Anonymous && ft.Kind() == reflect.Struct {
			sub := schemaFromStruct(ft)
			for k, v := range sub.Properties {
				s.Properties[k] = v
			}
			continue
		}

		jsonName := f.Tag.Get("json")
		if jsonName == "" {
			jsonName = strings.ToLower(f.Name)
		}
		s.Properties[strings.Split(jsonName, ",")[0]] = openapi3.NewSchemaRef("", schemaFromType(f.Type))
	}

	return s
}

func schemaFromType(t reflect.Type) *openapi3.Schema {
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
			return openapi3.NewBytesSchema()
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