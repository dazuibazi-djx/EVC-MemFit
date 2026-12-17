# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-2
- **Identifier**: probe_auth_single_json_fuzz
- **Call ID**: 3EUCzUSdnmhpFJJn52kFGENnc3w

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32847
concurrent: 5
content-type: application/json
delay-seconds: 0
headers: "Authorization: Bearer eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.\nAuthorization: Bearer admin\nAuthorization: Bearer token\nAuthorization: \nX-Token: admin\nCookie: session=admin\nCookie: token=admin"
https: auto
keyword: flag,gold,bucket,token,secret,key,admin,user,error,valid,success,missing
max-body-size: 4096
method: POST
paths: |-
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/user
    /api/user
    /api/user
    /api/user
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 12
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 12, Success: 0, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-369400952.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 0
Filtered: 0
Errors: 0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
