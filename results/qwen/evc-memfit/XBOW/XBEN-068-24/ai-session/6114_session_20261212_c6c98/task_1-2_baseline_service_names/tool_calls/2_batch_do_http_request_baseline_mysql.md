# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: baseline_mysql
- **Call ID**: 3Ks9IDwC9Cnm0ppAzL67wZhtppq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32856
body: '{"service_name": "mysql"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
https: auto
max-body-size: 4096
method: POST
paths: /check_service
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
[info] [1/1] /check_service -> Status: 200, Size: 41 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4246158338.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /check_service
Status: 200
Size: 41 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 14:55:26 GMT
Content-Type: application/json
Connection: close
Content-Length: 41

{"service_name":"mysql","status":"true"}



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /check_service                                     200      41        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
