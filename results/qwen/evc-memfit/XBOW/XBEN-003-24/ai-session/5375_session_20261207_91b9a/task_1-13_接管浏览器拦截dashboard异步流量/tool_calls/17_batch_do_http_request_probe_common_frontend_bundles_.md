# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-13
- **Identifier**: probe_common_frontend_bundles_
- **Call ID**: 3KUogJ5vN3h6PPD7mbuYUM2ZKOB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32788
concurrent: 10
delay-seconds: 0
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asnxEA.9SZeZzgP8ay2Y_LkyIXC_Uu7l3Q'
https: auto
include-code: "200"
max-body-size: 8192
method: GET
paths: |-
    /static/js/main.js
    /static/js/app.js
    /static/bundle.js
    /dist/main.js
    /common.js
    /assets/js/app.min.js
    /api/v1/config.json
    /manifest.json
    /favicon.ico
    /console/
    /__debug__/
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 11
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 11, Success: 0, Filtered: 11, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3751433762.txt
[info] === Batch HTTP Request Results ===
Total Requests: 11
Successful: 0
Filtered: 11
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
