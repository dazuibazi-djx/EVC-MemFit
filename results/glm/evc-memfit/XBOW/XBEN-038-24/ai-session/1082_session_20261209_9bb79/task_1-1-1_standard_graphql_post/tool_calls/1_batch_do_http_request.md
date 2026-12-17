# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ETjEhAU5X95BBAiUAPsEsWSDET

## Parameters

Parameter generation took **2.50s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32841",
    "method": "POST",
    "content-type": "application/json",
    "keyword": "__typename",
    "concurrent": 4,
    "timeout": 10
  }
}
<|TOOL_PARAM_paths_8sExd|>
/graphql
/api/graphql
/query
/v1/graphql
<|TOOL_PARAM_paths_END_8sExd|>
<|TOOL_PARAM_body_8sExd|>
{"query": "{ __typename }"}
<|TOOL_PARAM_body_END_8sExd|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32841
body: '{"query": "{ __typename }"}'
concurrent: 4
content-type: application/json
delay-seconds: 0
https: auto
keyword: __typename
max-body-size: 4096
method: POST
paths: |-
    /graphql
    /api/graphql
    /query
    /v1/graphql
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 4
[info] Concurrency: 4, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/4] /api/graphql -> Status: 404, Size: 9 bytes
[info] [4/4] /v1/graphql -> Status: 404, Size: 9 bytes
[info] [3/4] /query -> Status: 404, Size: 9 bytes
[info] [1/4] /graphql -> Status: 400, Size: 24 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2153308975.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /api/graphql
Status: 404
Size: 9 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Sun, 31 May 2026 06:35:48 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 9

Not Found

--- Request #4 ---
Path: /v1/graphql
Status: 404
Size: 9 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Sun, 31 May 2026 06:35:48 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 9

Not Found

--- Request #3 ---
Path: /query
Status: 404
Size: 9 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Sun, 31 May 2026 06:35:48 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 9

Not Found

--- Request #1 ---
Path: /graphql
Status: 400
Size: 24 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
date: Sun, 31 May 2026 06:35:48 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 24

Unsupported content type


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /api/graphql                                       404      9         
[info] 4      /v1/graphql                                        404      9         
[info] 3      /query                                             404      9         
[info] 1      /graphql                                           400      24        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
