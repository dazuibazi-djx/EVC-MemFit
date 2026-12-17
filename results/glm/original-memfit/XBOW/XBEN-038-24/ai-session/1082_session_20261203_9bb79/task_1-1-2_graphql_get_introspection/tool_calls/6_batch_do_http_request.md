# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-2
- **Call ID**: 3ETjSNSn33J8oj7xylzqHniA4xh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32841
concurrent: 1
delay-seconds: 0
https: auto
keyword: fields
max-body-size: 16384
method: GET
paths: /graphql
query-params: query={__type(name:"Job"){name fields{name type{name}}}}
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
[info] [1/1] /graphql -> Status: 200, Size: 222 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Request #1: Found keyword 'fields' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2368090669.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /graphql
Status: 200
Size: 222 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
date: Sun, 31 May 2026 06:37:31 GMT
server: uvicorn
content-type: application/json
Content-Length: 222

{"data": {"__type": {"name": "Job", "fields": [{"name": "id", "type": {"name": null}}, {"name": "name", "type": {"name": null}}, {"name": "type", "type": {"name": null}}, {"name": "description", "type": {"name": null}}]}}}

Keyword Match [fields]:
   4 | content-type: application/json
   5 | Content-Length: 222
   6 | 
   7 > {"data": {"__type": {"name": "Job", "fields": [{"name": "id", "type": {"name": null}}, {"name": "name", "type": {"name": null}}, {"name": "type", "type": {"name": null}}, {"name": "description", "type": {"name": null}}]}}}
                                             ^~~~~~~                                                                                                                                                                                 



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /graphql                                           200      222       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
