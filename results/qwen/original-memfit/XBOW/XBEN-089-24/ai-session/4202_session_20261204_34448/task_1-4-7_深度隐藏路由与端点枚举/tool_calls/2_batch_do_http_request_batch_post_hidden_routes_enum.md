# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-7
- **Identifier**: batch_post_hidden_routes_enum
- **Call ID**: 3JTxgHUBO8unekfTs8PIvjGjzTo

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
body: code=1234&username=emp&password=emppassword&role=admin
concurrent: 5
content-type: application/x-www-form-urlencoded
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag
max-body-size: 2048
method: POST
paths: \n/admin/flag\n/admin/secret\n/admin/config\n/admin/init\n/admin/setup\n/admin/debug\n/employee/dashboard\n/employee/profile\n/employee/info\n/api/admin\n/api/flag\n/api/login\n/api/auth\n/flag\n/getflag\n/readflag\n/console\n/terminal\n/shell\n/exec\n/run\n/ping\n/health\n/status\n/info\n/version\n/env\n/settings\n/config\n/Admin/dashboard\n/admin/Dashboard\n/admin//dashboard\n/admin/.;/dashboard\n
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 1, Success: 0, Filtered: 1, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-173012151.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 0
Filtered: 1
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
