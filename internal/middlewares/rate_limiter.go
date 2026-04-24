package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/redislib"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
)

// RateLimiterMiddleware limits requests to the specified count within the given window.
// The rate limit key is scoped per HTTP method + path + remote IP.
func RateLimiterMiddleware(maxRequests int, window time.Duration) httplib.Middleware {
	id := fmt.Sprintf("rate-limiter-%d-per-%s", maxRequests, window)
	return httplib.Middleware{
		ID: id,
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			key := fmt.Sprintf(
				"rate_limit:%s:%s:%s",
				ctx.Method(),
				ctx.Path(),
				ctx.RemoteIP().String(),
			)

			rctx := context.Background()
			count, err := redislib.Client.Incr(rctx, key).Result()
			if err != nil {
				httplib.ErrInternal[pkg.None](fmt.Errorf("rate limiter error: %w", err)).Send(ctx)
				return
			}

			if count == 1 {
				if err := redislib.Client.Expire(rctx, key, window).Err(); err != nil {
					httplib.ErrInternal[pkg.None](fmt.Errorf("rate limiter error: %w", err)).Send(ctx)
					return
				}
			}

			if count > int64(maxRequests) {
				ctx.Response.Header.Set("Retry-After", fmt.Sprintf("%.0f", window.Seconds()))
				httplib.Response[pkg.None]{
					StatusCode: http.StatusTooManyRequests,
					Message: httplib.ResponseMessage{
						Code: "too-many-requests",
						Text: fmt.Sprintf("Rate limit exceeded. Maximum %d request(s) per %s allowed.", maxRequests, window),
					},
					Data: pkg.Zero[pkg.None](),
				}.Send(ctx)
				return
			}

			next(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {},
	}
}
