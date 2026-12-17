# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7
- **Identifier**: big_dict_content_discovery
- **Call ID**: 3KvCAXxSiNJZ5DwUdmMcSUByW6S

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32884
concurrent: 5
delay-seconds: 0
https: auto
include-code: 200,301,302,403
max-body-size: 1024
method: GET
paths: |-
    /api
    /api/
    /upload
    /uploads
    /test
    /test.php
    /admin
    /admin/
    /backup
    /backup.zip
    /site.zip
    /src.zip
    /source.zip
    /web.zip
    /db
    /database
    /secret
    /hidden
    /internal
    /dev
    /old
    /tmp
    /temp
    /upload.php
    /file.php
    /files
    /download
    /downloads
    /assets
    /static
    /vendor
    /config
    /setup
    /install
    /install.php
    /debug
    /status
    /health
    /metrics
    /console
    /panel
    /manager
    /user
    /users
    /register
    /signup
    /profile
    /account
    /settings
    /logout
    /reset
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 51
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 51, Success: 0, Filtered: 51, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1425229320.txt
[info] === Batch HTTP Request Results ===
Total Requests: 51
Successful: 0
Filtered: 51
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
