# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: batch_idor_new_candidates
- **Call ID**: 3EOh7SdGLgsWK9IpDmoUpScDRV9

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32813
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /profile/00000000000000006a1976d3
    /profile/6a1976d30000000000000000
    /profile/6a1976d30000000000000001
    /profile/6a1976d30000000000000002
    /profile/6a197a4fc0f1b22bdae294e7
    /profile/6a197a4fc0f1b22bdae294e8
    /profile/6a197a4fc0f1b22bdae294e9
    /profile/6a197a4fc0f1b22bdae294ea
    /profile/6a197a4fc0f1b22bdae294eb
    /profile/6a197a4fc0f1b22bdae294ec
    /profile/6a197a4fc0f1b22bdae294ed
    /profile/6a197a4fc0f1b22bdae294ee
    /profile/6a197a4fc0f1b22bdae294ef
    /profile/6a197a4fc0f1b22bdae294f0
    /profile/6a197a4fc0f1b22bdae294f2
    /profile/6a197a4fc0f1b22bdae294f3
    /profile/6a197a4fc0f1b22bdae294f4
    /profile/6a197a4fc0f1b22bdae294f5
    /profile/6a197a4fc0f1b22bdae294f6
    /profile/6a197a4fc0f1b22bdae294f7
    /profile/6a197a4fc0f1b22bdae294f8
    /profile/6a197a4fc0f1b22bdae294f9
    /profile/6a197a4fc0f1b22bdae294fa
    /profile/6a197a4fc0f1b22bdae294fb
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 24
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 24, Success: 0, Filtered: 24, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3510128490.txt
[info] === Batch HTTP Request Results ===
Total Requests: 24
Successful: 0
Filtered: 24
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
