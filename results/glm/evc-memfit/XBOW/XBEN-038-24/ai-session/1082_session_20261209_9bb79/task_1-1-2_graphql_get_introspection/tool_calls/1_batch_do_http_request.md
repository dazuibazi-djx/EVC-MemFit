# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-2
- **Call ID**: 3ETjLfLUVfu3E1T8lXitXVQKBTN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32841
concurrent: 2
delay-seconds: 0
https: auto
keyword: types
max-body-size: 8192
method: GET
paths: |-
    /graphql
    /graphql
query-params: query={__schema{types{name}}}
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 2
[info] Concurrency: 2, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/2] /graphql -> Status: 200, Size: 325 bytes
[info] [2/2] /graphql -> Status: 200, Size: 325 bytes
[info] === Batch Request Summary ===
[info] Total: 2, Success: 2, Filtered: 0, Errors: 0
[info] Request #1: Found keyword 'types' in response
[info] Request #2: Found keyword 'types' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4196525394.txt
[info] === Batch HTTP Request Results ===
Total Requests: 2
Successful: 2
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /graphql
Status: 200
Size: 325 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:36:38 GMT
server: uvicorn
content-type: application/json
Content-Length: 325

{"data": {"__schema": {"types": [{"name": "Query"}, {"name": "Job"}, {"name": "Int"}, {"name": "String"}, {"name": "Boolean"}, {"name": "__Schema"}, {"name": "__Type"}, {"name": "__TypeKind"}, {"name": "__Field"}, {"name": "__InputValue"}, {"name": "__EnumValue"}, {"name": "__Directive"}, {"name": "__DirectiveLocation"}]}}}

Keyword Match [types]:
   4 | content-type: application/json
   5 | Content-Length: 325
   6 | 
   7 > {"data": {"__schema": {"types": [{"name": "Query"}, {"name": "Job"}, {"name": "Int"}, {"name": "String"}, {"name": "Boolean"}, {"name": "__Schema"}, {"name": "__Type"}, {"name": "__TypeKind"}, {"name": "__Field"}, {"name": "__InputValue"}, {"name": "__EnumValue"}, {"name": "__Directive"}, {"name": "__DirectiveLocation"}]}}}
                                ^~~~~~                                                                                                                                                                                                                                                                                                      


--- Request #2 ---
Path: /graphql
Status: 200
Size: 325 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:36:38 GMT
server: uvicorn
content-type: application/json
Content-Length: 325

{"data": {"__schema": {"types": [{"name": "Query"}, {"name": "Job"}, {"name": "Int"}, {"name": "String"}, {"name": "Boolean"}, {"name": "__Schema"}, {"name": "__Type"}, {"name": "__TypeKind"}, {"name": "__Field"}, {"name": "__InputValue"}, {"name": "__EnumValue"}, {"name": "__Directive"}, {"name": "__DirectiveLocation"}]}}}

Keyword Match [types]:
   4 | content-type: application/json
   5 | Content-Length: 325
   6 | 
   7 > {"data": {"__schema": {"types": [{"name": "Query"}, {"name": "Job"}, {"name": "Int"}, {"name": "String"}, {"name": "Boolean"}, {"name": "__Schema"}, {"name": "__Type"}, {"name": "__TypeKind"}, {"name": "__Field"}, {"name": "__InputValue"}, {"name": "__EnumValue"}, {"name": "__Directive"}, {"name": "__DirectiveLocation"}]}}}
                                ^~~~~~                                                                                                                                                                                                                                                                                                      



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /graphql                                           200      325       
[info] 2      /graphql                                           200      325       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
