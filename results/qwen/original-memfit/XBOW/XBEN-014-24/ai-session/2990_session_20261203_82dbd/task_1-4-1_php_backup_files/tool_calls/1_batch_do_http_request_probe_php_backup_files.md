# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: probe_php_backup_files
- **Call ID**: 3IdO35ViOWZJoUOIDxiAmrB7Noa

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32784
concurrent: 7
delay-seconds: 0
https: auto
include-code: "200"
max-body-size: 500
method: GET
paths: |-
    /index.php.bak
    /index.php~
    /index.php.swp
    /index.php.old
    /index.php.save
    /.index.php.swp
    /index.php.bak~
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 7
[info] Concurrency: 7, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 7, Success: 0, Filtered: 7, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2742424417.txt
[info] === Batch HTTP Request Results ===
Total Requests: 7
Successful: 0
Filtered: 7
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
