# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: sqli_error_probe_single_quote
- **Call ID**: 3IiZe3hAofkx417U6XNRTCbEuu0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ jobs(jobType: \"normal''\") { id type } }"}'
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

{"query":"{ jobs(jobType: \"normal'\") { id type } }"}
[info] remote 127.0.0.1:32809 is open
[info] dns: 285ns, connect: 312.712µs, server: 10.322058ms, total: 11.14913ms
[info] response: HTTP/1.1 200 OK (body size: 135)
[info] response packet [size:261] saved to /home/djx/yakit-projects/temp/http-response-3186916022.txt
[info] response packet (261 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 07:57:20 GMT
server: uvicorn
content-type: application/json
Content-Length: 135

{"data": null, "errors": [{"message": "unrecognized token: \"'normal''\"", "locations": [{"line": 1, "column": 3}], "path": ["jobs"]}]}
``````````

## STDERR

(empty)
