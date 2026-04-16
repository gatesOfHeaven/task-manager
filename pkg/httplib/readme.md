# httplib Package

HTTP utilities for building REST API endpoints with type-safe request/response handling, middleware chaining, and OpenAPI documentation.

## Overview

`httplib` provides a framework for building HTTP endpoints in this project. It emphasizes:

- **Type-safe request/response handling** through Go generics
- **Composable middleware** with dependency resolution
- **Automatic request validation** using struct tags
- **Standardized error responses** across the API
- **OpenAPI/Swagger integration** for API documentation
- **HTTP client utilities** for service-to-service communication

## Core Concepts

### Request and Response Handling

Requests and responses are generic types parameterized by their component types:

**Request[P, Q, B, H]**: Represents an incoming HTTP request
- `P`: Path parameters (e.g., `/users/{userId}`)
- `Q`: Query parameters (e.g., `?page=1&limit=10`)
- `B`: Request body (JSON)
- `H`: Headers and cookies

**Response[R]**: Represents an HTTP response
- `StatusCode`: HTTP status code
- `Message`: Code and text message
- `Data`: Generic response payload

### Endpoint Interface

All endpoints implement the `Endpoint[P, Q, B, H, R]` interface:

```go
type Endpoint[P, Q, B, H, R any] interface {
	GetPath() string                             // e.g. "/api/v1/users"
	GetMethod() string                           // e.g. http.MethodPost
	GetSummary() string                          // For OpenAPI/Swagger docs
	Handle(req Request[P, Q, B, H]) Response[R] // Business logic
}
```

### Middleware Architecture

Middleware is structured with dependencies and can modify both request handling and OpenAPI spec:

```go
type Middleware struct {
	ID            string                                           // Unique identifier
	PreRequisites []Middleware                                     // Dependencies
	Handle        func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) // Chain logic
	OpenApi       func(op *openapi3.Operation)                    // Spec enhancer
}
```

Middleware dependencies are automatically resolved using topological sorting (DFS), ensuring correct execution order.

## Architecture & Design

### Request Binding and Validation

Requests automatically bind values to struct fields using tags:

- `path:"paramName"` – Bind path parameters
- `query:"paramName"` – Bind query parameters
- `json:"fieldName"` – Bind JSON body (automatic via encoding/json)
- `header:"Header-Name"` – Bind headers
- `cookie:"cookieName"` – Bind cookies

struct values are validated using the `validator` package. Validation errors are automatically collected and returned as a `422 Unprocessable Entity` response.

### Endpoint Registration

Endpoints are registered with middleware using `RegisterEndpoint`:

```go
httplib.RegisterEndpoint(router, endpoint, []httplib.Middleware{
	authMiddleware,
	permissionMiddleware,
})
```

The function:
1. Resolves middleware dependencies (using DFS)
2. Chains middlewares around the endpoint handler
3. Routes to the appropriate HTTP method
4. Updates the OpenAPI spec (each middleware can add security schemes, parameters, etc.)

### Context Propagation

Middleware can provide values that endpoints access via context utilities:

- `Provide[T](ctx, value)` – Store a value in request context
- `Resolve[T](ctx)` – Retrieve a value from request context
- `GetRequestHeaders[H](ctx)` – Extract headers struct from context

### Response Status Helpers

Helper functions generate standardized error responses:

- `ErrBadRequest[R](msg string)` – 400 Bad Request
- `ErrUnauthorized[R](msg string)` – 401 Unauthorized
- `ErrForbidden[R](msg string)` – 403 Forbidden
- `ErrNotFound[R](msg string)` – 404 Not Found
- `ErrConflict[R](msg string)` – 409 Conflict
- `ErrUnprocessable[R](msg string)` – 422 Unprocessable Entity
- `ErrInternal[R](err error)` – 500 Internal Server Error (logs the error)

All error functions return a response with `Message` and empty `Data` field.

## Key Components

### Request[P, Q, B, H]

Encapsulates an incoming HTTP request with all parsed components:

- `Ctx` – FastHTTP request context for low-level access
- `PathParams` – Struct containing path parameters
- `QueryParams` – Struct containing query string parameters
- `Body` – Struct containing JSON body
- `Headers` – Struct containing headers and cookies

Creation automatically binds and validates all fields based on struct tags. Returns `(request, valid bool)` where `valid` is false if validation errors occurred (response is auto-sent to client).

### Response[T]

Encapsulates an HTTP response to be sent to the client:

- `StatusCode` – HTTP status code (not included in JSON)
- `Message` – Object with `Code` (machine-readable) and `Text` (human-readable)
- `Data` – Generic payload of type T

Methods:
- `Send(ctx)` – Sends the response as JSON to the client; logs server errors (5xx)
- `IsSuccess()` – True for 2xx status codes
- `IsError()` – True for 4xx or 5xx status codes
- `IsClientError()` – True for 4xx status codes
- `IsServerError()` – True for 5xx status codes

### Middleware

Middleware provides extension points for cross-cutting concerns (auth, logging, permissions, etc.).

The `Handle` function receives the current request context and a `next` handler to call:

```go
Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
	// Pre-processing
	user := authenticateRequest(ctx)
	httplib.Provide(ctx, user)
	
	// Call next handler in chain
	next(ctx)
	
	// Post-processing (e.g., logging)
}
```

PreRequisites are other Middleware that must execute before this one. The resolver ensures correct ordering.

### Client[T]

Generic HTTP client for making outbound requests:

```go
type Client[T any] struct {
	URI         string
	Method      string
	Headers     map[string]string
	QueryParams map[string]string
	Body        any
}
```

- `Do()` – Executes the request and returns `Response[T], error`
- Supports JSON and XML request/response bodies
- Logs all requests with curl representation for debugging
- Handles error responses by returning them with an error

## Usage Examples

### Define an Endpoint

```go
type GetUserEndpoint struct{}

func (GetUserEndpoint) GetPath() string    { return "/api/v1/users/{userId}" }
func (GetUserEndpoint) GetMethod() string  { return http.MethodGet }
func (GetUserEndpoint) GetSummary() string { return "Get a user by ID" }

func (GetUserEndpoint) Handle(
	req httplib.Request[GetUserParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[UserResponse] {
	userID := req.PathParams.UserID
	// Fetch user from database...
	return httplib.Response[UserResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "User found"},
		Data:       user,
	}
}

type GetUserParams struct {
	UserID string `path:"userId"`
}
```

### Register with Middleware

```go
httplib.RegisterEndpoint(r, GetUserEndpoint{}, []httplib.Middleware{
	authMiddleware,
	logMiddleware,
})
```

### Handle Request Body and Query

```go
type CreateUserEndpoint struct{}

func (CreateUserEndpoint) GetPath() string    { return "/api/v1/users" }
func (CreateUserEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateUserEndpoint) GetSummary() string { return "Create a new user" }

func (CreateUserEndpoint) Handle(
	req httplib.Request[pkg.None, CreateUserQuery, CreateUserBody, pkg.None],
) httplib.Response[UserResponse] {
	// req.Body contains JSON fields
	// req.QueryParams contains query string fields
	email := req.Body.Email
	notify := req.QueryParams.NotifyUser
	
	// Create user...
	return httplib.Response[UserResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "User created"},
		Data:       newUser,
	}
}

type CreateUserBody struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name" validate:"required"`
}

type CreateUserQuery struct {
	NotifyUser bool `query:"notify"`
}
```

### Use Middleware Context

```go
type MyEndpoint struct{}

func (MyEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	// Retrieve user injected by auth middleware
	user := httplib.Resolve[db.User](req.Ctx)
	
	// Use user in business logic...
	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
	}
}
```

### Create Middleware with Dependencies

```go
var AuthMiddleware = httplib.Middleware{
	ID: "auth",
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		token := string(ctx.Request.Header.Peek("Authorization"))
		user, err := validateToken(token)
		if err != nil {
			httplib.Response[pkg.None]{
				StatusCode: http.StatusUnauthorized,
				Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Invalid token"},
			}.Send(ctx)
			return
		}
		httplib.Provide(ctx, user)
		next(ctx)
	},
	OpenApi: func(op *openapi3.Operation) {
		op.Security = append(op.Security, openapi3.SecurityRequirement{
			"BearerAuth": []string{},
		})
	},
}

var PermissionMiddleware = httplib.Middleware{
	ID: "permission",
	PreRequisites: []httplib.Middleware{AuthMiddleware}, // Must run after auth
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		user := httplib.Resolve[db.User](ctx)
		if !user.IsAdmin {
			httplib.Response[pkg.None]{
				StatusCode: http.StatusForbidden,
				Message:    httplib.ResponseMessage{Code: "forbidden", Text: "Admin required"},
			}.Send(ctx)
			return
		}
		next(ctx)
	},
}
```

### Make Outbound HTTP Requests

```go
client := httplib.Client[ExternalResponse]{
	URI:    "https://api.example.com/data",
	Method: http.MethodPost,
	Headers: map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer token",
	},
	Body: map[string]string{"key": "value"},
}

resp, err := client.Do()
if err != nil {
	return httplib.ErrInternal[MyResponse](err)
}

if resp.IsError() {
	return httplib.Response[MyResponse]{
		StatusCode: http.StatusBadGateway,
		Message:    httplib.ResponseMessage{Code: "external-error", Text: resp.Message.Text},
	}
}

return httplib.Response[MyResponse]{
	StatusCode: http.StatusOK,
	Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
	Data:       resp.Data,
}
```

## Request Validation

Validation errors are automatically detected and returned with detailed location and code information:

```json
{
	"statusCode": 422,
	"message": {
		"code": "validation-error",
		"text": "There were validation errors"
	},
	"data": [
		{
			"location": "request.body.email",
			"code": "validation.required",
			"text": "Email is required"
		}
	]
}
```

Use struct tags with the `validator` package to enforce validation rules:

```go
type RequestBody struct {
	Email string `json:"email" validate:"required,email"`
	Age   int    `json:"age" validate:"required,min=0,max=150"`
}
```
