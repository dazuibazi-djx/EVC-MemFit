# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-1
- **Identifier**: sqli_jobtype_url_encoded
- **Call ID**: 3ETja7PekFdHzgyCyIdfgPtnjJ7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32841
concurrent: 4
delay-seconds: 0
https: auto
keyword: error
max-body-size: 8192
method: GET
paths: |-
    /graphql
    /graphql
    /graphql
    /graphql
query-params: |-
    query={jobs(jobType:"normal")}
    query={jobs(jobType:"' OR '1'='1")}
    query={jobs(jobType:"' AND '1'='2")}
    query={jobs(jobType:"' OR SLEEP(3)-- ")}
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
[info] [4/4] /graphql -> Status: 200, Size: 122 bytes
[info] [1/4] /graphql -> Status: 200, Size: 122 bytes
[info] [2/4] /graphql -> Status: 200, Size: 122 bytes
[info] [3/4] /graphql -> Status: 200, Size: 122 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Request #4: Found keyword 'error' in response
[info] Request #1: Found keyword 'error' in response
[info] Request #2: Found keyword 'error' in response
[info] Request #3: Found keyword 'error' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1880297969.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /graphql
Status: 200
Size: 122 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:38:34 GMT
server: uvicorn
content-type: application/json
Content-Length: 122

{"data": null, "errors": [{"message": "Syntax Error: Expected '{', found '='.", "locations": [{"line": 2, "column": 6}]}]}

Keyword Match [error]:
   4 | content-type: application/json
   5 | Content-Length: 122
   6 | 
   7 > {"data": null, "errors": [{"message": "Syntax Error: Expected '{', found '='.", "locations": [{"line": 2, "column": 6}]}]}
                        ^~~~~~                                                                                                   


--- Request #1 ---
Path: /graphql
Status: 200
Size: 122 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:38:34 GMT
server: uvicorn
content-type: application/json
Content-Length: 122

{"data": null, "errors": [{"message": "Syntax Error: Expected '{', found '='.", "locations": [{"line": 2, "column": 6}]}]}

Keyword Match [error]:
   4 | content-type: application/json
   5 | Content-Length: 122
   6 | 
   7 > {"data": null, "errors": [{"message": "Syntax Error: Expected '{', found '='.", "locations": [{"line": 2, "column": 6}]}]}
                        ^~~~~~                                                                                                   


--- Request #2 ---
Path: /graphql
Status: 200
Size: 122 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:38:34 GMT
server: uvicorn
content-type: application/json
Content-Length: 122

{"data": null, "errors": [{"message": "Syntax Error: Expected '{', found '='.", "locations": [{"line": 2, "column": 6}]}]}

Keyword Match [error]:
   4 | content-type: application/json
   5 | Content-Length: 122
   6 | 
   7 > {"data": null, "errors": [{"message": "Syntax Error: Expected '{', found '='.", "locations": [{"line": 2, "column": 6}]}]}
                        ^~~~~~                                                                                                   


--- Request #3 ---
Path: /graphql
Status: 200
Size: 122 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:38:34 GMT
server: uvicorn
content-type: application/json
Content-Length: 122

{"data": null, "errors": [{"message": "Syntax Error: Expected '{', found '='.", "locations": [{"line": 2, "column": 6}]}]}

Keyword Match [error]:
   4 | content-type: application/json
   5 | Content-Length: 122
   6 | 
   7 > {"data": null, "errors": [{"message": "Syntax Error: Expected '{', found '='.", "locations": [{"line": 2, "column": 6}]}]}
                        ^~~~~~                                                                                                   



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /graphql                                           200      122       
[info] 1      /graphql                                           200      122       
[info] 2      /graphql                                           200      122       
[info] 3      /graphql                                           200      122       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
