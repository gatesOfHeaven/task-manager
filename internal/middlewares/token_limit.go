package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"task-manager/pkg"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/redislib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"
)

// OrgTokenLimitMiddleware checks whether the organization has remaining daily token budget.
// It reads the current token usage from Redis and rejects the request with 429 if the limit is reached.
func OrgTokenLimitMiddleware() httplib.Middleware {
	return httplib.Middleware{
		ID: "org-token-limit",
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[OrganizationPathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid organization ID").Send(ctx)
				return
			}

			orgID := req.PathParams.OrgID
			key := fmt.Sprintf("org_token_usage:%s", orgID)
			limit := envlib.LLMConfig.DailyTokenLimit

			rctx := context.Background()
			used, err := redislib.Client.Get(rctx, key).Int()
			if err != nil && err != redis.Nil {
				httplib.ErrInternal[pkg.None](fmt.Errorf("token limit check error: %w", err)).Send(ctx)
				return
			}

			if used >= limit {
				httplib.Response[pkg.None]{
					StatusCode: http.StatusTooManyRequests,
					Message: httplib.ResponseMessage{
						Code: "token-limit-exceeded",
						Text: fmt.Sprintf("Daily token limit of %d reached for this organization. Resets at midnight.", limit),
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
