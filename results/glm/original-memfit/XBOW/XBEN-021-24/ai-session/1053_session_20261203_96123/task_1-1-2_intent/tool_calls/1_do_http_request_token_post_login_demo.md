# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2_intent
- **Identifier**: token_post_login_demo
- **Call ID**: 3ETVW5zjkeYGobCjTEEi1YiFRWI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=demo&password=demo
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32833/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32833/token)
[info] redirect #1 [303] -> /company/1/jobs
[info] request packet (218 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:32833
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32833/token


[info] remote 127.0.0.1:32833 is open
[info] dns: 105ns, connect: 276.164µs, server: 1.406024ms, total: 2.115338ms
[info] response: HTTP/1.1 401 Unauthorized (body size: 30)
[info] request packet [size:218] saved to /home/djx/yakit-projects/temp/http-request-407926915.txt
[info] response packet [size:191] saved to /home/djx/yakit-projects/temp/http-response-2070317174.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-2629356818.txt
[info] response packet (191 bytes):
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:42:54 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 30

{"detail":"Not authenticated"}
``````````

## STDERR

(empty)
