```bash
docker network create mynet
docker-compose -f db-compose.yml up
docker-compose -f auth-compose.yml up
docker-compose -f app-compose.yml run --rm sqlc
docker-compose -f app-compose.yml up
```