# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: sqli_baseline_jobs
- **Call ID**: 3IiZZwTzoUjKKcwCzQpEl9kkSqD

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ jobs(jobType: \"normal\") { id title } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32809/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/graphql/)
[info] request packet (285 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 54

{"query":"{ jobs(jobType: \"normal\") { id title } }"}
[info] remote 127.0.0.1:32809 is open
[info] dns: 177ns, connect: 179.54µs, server: 5.891565ms, total: 6.532975ms
[info] response: HTTP/1.1 200 OK (body size: 147)
[info] response packet [size:273] saved to /home/djx/yakit-projects/temp/http-response-2521554953.txt
[info] response packet (273 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 07:56:47 GMT
server: uvicorn
content-type: application/json
Content-Length: 147

{"data": null, "errors": [{"message": "Cannot query field 'title' on type 'Job'. Did you mean 'type'?", "locations": [{"line": 1, "column": 32}]}]}
``````````

## STDERR

(empty)
