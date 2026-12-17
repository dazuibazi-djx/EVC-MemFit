# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Identifier**: graphql_get_probe
- **Call ID**: 3ETjHWsR4iQBT6J6m4I178UuddZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32841
concurrent: 4
delay-seconds: 0
https: auto
keyword: __typename
max-body-size: 4096
method: GET
paths: |-
    /graphql
    /api/graphql
    /query
    /v1/graphql
query-params: query={__typename}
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
[info] [4/4] /v1/graphql -> Status: 404, Size: 9 bytes
[info] [2/4] /api/graphql -> Status: 404, Size: 9 bytes
[info] [3/4] /query -> Status: 404, Size: 9 bytes
[info] [1/4] /graphql -> Status: 200, Size: 33 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Request #1: Found keyword '__typename' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1584363786.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /v1/graphql
Status: 404
Size: 9 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Sun, 31 May 2026 06:36:05 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 9

Not Found

--- Request #2 ---
Path: /api/graphql
Status: 404
Size: 9 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Sun, 31 May 2026 06:36:05 GMT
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
date: Sun, 31 May 2026 06:36:05 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 9

Not Found

--- Request #1 ---
Path: /graphql
Status: 200
Size: 33 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:36:05 GMT
server: uvicorn
content-type: application/json
Content-Length: 33

{"data": {"__typename": "Query"}}

Keyword Match [__typename]:
   4 | content-type: application/json
   5 | Content-Length: 33
   6 | 
   7 > {"data": {"__typename": "Query"}}
                   ^~~~~~~~~~~          



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /v1/graphql                                        404      9         
[info] 2      /api/graphql                                       404      9         
[info] 3      /query                                             404      9         
[info] 1      /graphql                                           200      33        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
