# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: fuzz_order_archive_mixed_range
- **Call ID**: 3Ib1qWxFlGCJ48y2OPUJ8vaWKXt

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32772
concurrent: 20
delay-seconds: 0
exclude-code: "404"
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc'
https: auto
max-body-size: 4096
method: GET
paths: |-
    /order/1/archive
    /order/2/archive
    /order/3/archive
    /order/4/archive
    /order/5/archive
    /order/10/archive
    /order/50/archive
    /order/100/archive
    /order/999/archive
    /order/10032/archive
    /order/10031/archive
    /order/10033/archive
    /order/100001/archive
    /order/200001/archive
    /order/300000/archive
    /order/300500/archive
    /order/300501/archive
    /order/300502/archive
    /order/301000/archive
    /order/400001/archive
redirect-times: 0
regexp-match: flag|FLAG|CTF|secret|key
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 20, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 20, Success: 0, Filtered: 20, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2956350839.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 0
Filtered: 20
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
