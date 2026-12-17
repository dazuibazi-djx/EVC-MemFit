# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: fuzz_password_only_fixed_heade
- **Call ID**: 3EKvyw1F6uI8pTXbOyTWJuNZ6gf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
exclude-size: "239"
https: auto
keyword: flag{
max-body-size: 8192
method: POST
packet: |-
    POST /password/flag HTTP/1.1
    Host: 127.0.0.1:32784
    Content-Type: application/x-www-form-urlencoded
    X-UserId: 10052

    username=flag&password={{PATH}}&user_id=10052
paths: |-
    password
    123456
    flag
    qwerty
    abc123
    letmein
    welcome
    monkey
    dragon
    master
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 10, Success: 0, Filtered: 10, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-188849311.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 0
Filtered: 10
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
