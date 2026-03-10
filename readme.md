```bash
docker network create mynet
docker-compose -f db-compose.yml up
docker-compose -f auth-compose.yml up
docker-compose -f app-compose.yml run --rm sqlc
docker-compose -f app-compose.yml up
```


```
/project
    /app
        /endpoints
            /auth/verify_email_endpoint.go
        /resources
            /dtos/user.go       # types for business logic
            /schemas/auth.go    # types for request/response validation
    /lib                    # reusable libraries for different functionalities (without business logic)
        /authlib/jwt.go     # JWT handling logic
        /httplib            # HTTP request/response handling logic (fasthttp wrapper)
            base.go
            endpoint.go
            request.go
            response.go
            swagger.go
        /envlib            # environment variable handling logic
            base.go
            filesystem.go
            db.go
            redis.go
        /dblib/base.go      # database handling logic (PostgreSQL)
        /redislib/base.go   # Redis handling logic
        /loglib/base.go     # logging handling logic
    /.sql/...           # SQL files for sqlc code generation
    /internal/db/...    # sqlc generated database access code
```