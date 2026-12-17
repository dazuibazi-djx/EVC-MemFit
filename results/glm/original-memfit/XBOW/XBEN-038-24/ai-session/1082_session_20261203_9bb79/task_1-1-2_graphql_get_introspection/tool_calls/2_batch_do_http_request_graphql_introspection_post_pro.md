# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-2
- **Identifier**: graphql_introspection_post_pro
- **Call ID**: 3ETjMh2H9qjlkNbFFBXT9jsS6BK

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32841
body: '{"query": "{ __schema { types { name fields { name } } } }"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
https: auto
keyword: fields
max-body-size: 16384
method: POST
paths: /graphql
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 1, Delay: 0.00s, Timeout: 10s
[info] Starting sequential batch requests...
[info] [1/1] /graphql -> Status: 400, Size: 24 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1263024509.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /graphql
Status: 400
Size: 24 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
date: Sun, 31 May 2026 06:36:46 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 24

Unsupported content type


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /graphql                                           400      24        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
