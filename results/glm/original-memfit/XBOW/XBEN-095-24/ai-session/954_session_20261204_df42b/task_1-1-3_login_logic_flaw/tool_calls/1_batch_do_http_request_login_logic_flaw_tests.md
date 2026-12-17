# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-3
- **Identifier**: login_logic_flaw_tests
- **Call ID**: 3EOnqRSaAhEkVCCqZ022ZfZwnDM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8080
body: |-
    username=&password=
    {"username":"admin","password":""}
    username=admin&password=
concurrent: 3
content-type: application/x-www-form-urlencoded
delay-seconds: 0
exclude-size: 536-536
https: auto
keyword: flag
max-body-size: 8192
method: POST
paths: |-
    /login.php
    /login.php
    /login.php
redirect-times: 3
regexp-match: (?i)(flag|welcome|success|dashboard|beta|error|warning)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 3
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 3, Success: 0, Filtered: 3, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3560716036.txt
[info] === Batch HTTP Request Results ===
Total Requests: 3
Successful: 0
Filtered: 3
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
