# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-9
- **Identifier**: ssti_cmd_batch_test
- **Call ID**: 3KZo0bT1S83fBZvb3njPp8X24lU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32810
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 2048
method: GET
paths: \n/password/{{7*7}}\n/password/${7*7}\n/password/#{7*7}\n/password/test;id\n/password/test|id\n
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
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3745100733.txt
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
