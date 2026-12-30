# Assignment 2 - Concurrent web server
## Run

```bash
go run .
```

## Endpoints

| Method | Path        | Success | Errors |
|--------|-------------|---------|--------|
| POST   | /data       | 201     | 400    |
| GET    | /data       | 200     | –      |
| GET    | /data/{key} | 200     | 404    |
| DELETE | /data/{key} | 200     | 404    |
| GET    | /stats      | 200     | –      |

## Curl sessions

```text
$ curl -X POST localhost:8080/data -d '{"key":"k1","value":"v1"}'
- {"key":"k1","value":"v1"}
 
$ curl -X POST localhost:8080/data -d '{"key":"k2"}'
- {"error":"key and value are required"}
 
$ curl localhost:8080/data
- {"k1":"v1"}
 
$ curl localhost:8080/data/k1
- {"key":"k1","value":"v1"}
 
$ curl localhost:8080/data/k9
- {"error":"key k9 not found"}
 
$ curl -X DELETE localhost:8080/data/k1
- {"deleted":"k1"}
 
$ curl -X PUT localhost:8080/data
- {"error":"method not allowed"}
 
$ curl localhost:8080/nope
- {"error":"path not found"}
 
$ curl localhost:8080/stats
- {"requests":9,"keys":0,"uptime_seconds":13}
```

## Race test
ran the server with the race detector in first terminal and the load generator in second:

```bash
go run -race . 
go run ./cmd/load
```

The load generator starts 50 goroutines, and each one sends 20 POST requests with its own keys.


```text
POST /data: 1000 ok, 0 failed
requests sent: 1001 (POST + 1 GET /stats)
server reports: 1001 requests, 1000 keys
```

The server reports 1001 requests because `GET /stats` is counted too.

The race detector didn't report any data race.