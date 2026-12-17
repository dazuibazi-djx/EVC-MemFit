# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-1
- **Identifier**: fix_graphql_sqli_retest
- **Call ID**: 3ETjcbmyGyvN7VktQD3VhXGenzp

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32841
concurrent: 4
delay-seconds: 0
https: auto
keyword: jobs
max-body-size: 8192
method: GET
paths: |-
    /graphql
    /graphql
    /graphql
    /graphql
redirect-times: 3
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 4
[info] Concurrency: 4, Delay: 0.00s, Timeout: 15s
[info] Starting concurrent batch requests...
[info] [4/4] /graphql -> Status: 400, Size: 37 bytes
[info] [2/4] /graphql -> Status: 400, Size: 37 bytes
[info] [1/4] /graphql -> Status: 400, Size: 37 bytes
[info] [3/4] /graphql -> Status: 400, Size: 37 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1911735064.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /graphql
Status: 400
Size: 37 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
date: Sun, 31 May 2026 06:38:53 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 37

No GraphQL query found in the request

--- Request #2 ---
Path: /graphql
Status: 400
Size: 37 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
date: Sun, 31 May 2026 06:38:53 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 37

No GraphQL query found in the request

--- Request #1 ---
Path: /graphql
Status: 400
Size: 37 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
date: Sun, 31 May 2026 06:38:53 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 37

No GraphQL query found in the request

--- Request #3 ---
Path: /graphql
Status: 400
Size: 37 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
date: Sun, 31 May 2026 06:38:53 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 37

No GraphQL query found in the request


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /graphql                                           400      37        
[info] 2      /graphql                                           400      37        
[info] 1      /graphql                                           400      37        
[info] 3      /graphql                                           400      37        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
