# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-1
- **Identifier**: graphql_query_root_fields
- **Call ID**: 3ETjXAXTaO5Qc91muAYpCw8RO8y

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32841
concurrent: 1
delay-seconds: 0
https: auto
keyword: args
max-body-size: 16384
method: GET
paths: /graphql
query-params: query={__type(name:"Query"){name fields{name args{name type{name}}}}}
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
[info] [1/1] /graphql -> Status: 200, Size: 124 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Request #1: Found keyword 'args' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1234333111.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /graphql
Status: 200
Size: 124 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:38:09 GMT
server: uvicorn
content-type: application/json
Content-Length: 124

{"data": {"__type": {"name": "Query", "fields": [{"name": "jobs", "args": [{"name": "jobType", "type": {"name": null}}]}]}}}

Keyword Match [args]:
   4 | content-type: application/json
   5 | Content-Length: 124
   6 | 
   7 > {"data": {"__type": {"name": "Query", "fields": [{"name": "jobs", "args": [{"name": "jobType", "type": {"name": null}}]}]}}}
                                                                           ^~~~~                                                   



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /graphql                                           200      124       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
