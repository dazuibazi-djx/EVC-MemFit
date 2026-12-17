# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-6
- **Identifier**: apache_unprotected_paths_and_a
- **Call ID**: 3KnzqWYdWsj1Xf86g2GzwTptj5X

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32840
concurrent: 5
delay-seconds: 0
exclude-code: 401,403
https: auto
max-body-size: 8192
method: GET
paths: |-
    /icons/
    /error/
    /manual/
    /server-manual/
    /apache-default/
    /debian/
    /README
    /index.html
    /index.php
    /cgi-bin/
    /test
    /robots.txt
    /.env
    /backup
    /source/
    /flag
    /api/
    /health
    /status
    /ping
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 20, Success: 0, Filtered: 20, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2828024197.txt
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
