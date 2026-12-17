# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-4
- **Identifier**: fetch_posts_full_html_scan
- **Call ID**: 3KtaL4aMf5cGyv19YVnKGpg2CSg

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32868
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 12000
method: GET
paths: |-
    /post.php?id=ScriptKiddie.php
    /post.php?id=Introduction-to-Machine-Learning.php
    /post.php?id=EternalBlue.php
    /post.php?id=The-Importance-of-Cybersecurity.php
    /post.php?id=Advances-in-Renewable-Energy.php
    /index.php
redirect-times: 3
regexp-match: '[A-Za-z0-9+/]{10,}={0,2}'
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 6
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/6] /post.php?id=ScriptKiddie.php -> Status: 200, Size: 7971 bytes
[info] [2/6] /post.php?id=Introduction-to-Machine-Learning.php -> Status: 200, Size: 7596 bytes
[info] [3/6] /post.php?id=EternalBlue.php -> Status: 200, Size: 7322 bytes
[info] [4/6] /post.php?id=The-Importance-of-Cybersecurity.php -> Status: 200, Size: 7708 bytes
[info] [5/6] /post.php?id=Advances-in-Renewable-Energy.php -> Status: 200, Size: 7709 bytes
[info] [6/6] /index.php -> Status: 200, Size: 9213 bytes
[info] === Batch Request Summary ===
[info] Total: 6, Success: 6, Filtered: 0, Errors: 0
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #1: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #2: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #3: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #4: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #5: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Request #6: Found regexp '[A-Za-z0-9+/]{10,}={0,2}' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-765397860.txt
[info] === Batch HTTP Request Results ===
Total Requests: 6
Successful: 6
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /post.php?id=ScriptKiddie.php
Status: 200
Size: 7971 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 03:07:39 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7971


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | How a Script Kiddie Tried to Hack the Unhackable</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    How a Script Kiddie Tried to Hack the Unhackable                </h1>
                <p class="lead mb-3">
                    A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <img style="max-height: 600px;" src="static/images/script_kiddie.jpg"  class="img-fluid mb-4">
    <p>
        In the vast, echoing chambers of the internet, there lurks a variety of creatures. Today, let's talk about one of the lesser, yet noisily annoying entities: the script kiddie. Oh, and not just any kiddie—a wannabe cyberpunk who thought they could tango with Encoder64 using a textbook LFI trick. Cute, right?
    </p>
    <h2>The Myth, The Legend</h2>
    <p>
        As many of you know, my journey in the cyber realm is paved with the shattered dreams of those who dared to challenge my digital fortress. It's not just about the skills, but the sheer audacity to think outside the box—something our little intruder sorely lacks.
    </p>
    <h2>Script Kiddie's Folly</h2>
    <p>
        Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
    </p>
    <p>
        Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.
    </p>
    <h2>Philosophy of a Hacker</h2>
    <p>
        While I craft digital shields and wield binary swords, I also preach and practice the ethical creed. My battlefield is strewn with the fallen scripts and broken codes of those who oppose the sanctity of the internet, yet I stand not as a destroyer, but as a protector.
    </p>
    <h2>Lessons Learned?</h2>
    <p>
        What can we learn from PwnZilla123's misadventure? First, if you aim at kings, you best not miss. Second, real hacking isn't something you can learn from an online crash course or get with a tool you downloaded from some shady corner of the internet.
    </p>
    <h2>Legacy and Future</h2>
    <p>
        As I continue my watch over our digital domains, let this be a lesson to all script kiddies: Encoder64 is watching, always watching. And to the rest of my fellow netizens, sleep soundly. For every PwnZilla123, there's an Encoder64, guarding the gates, one hack at a time.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">
  14 >     <title>Encoder64 Blog | How a Script Kiddie Tried to Hack the Unhackable</title>
                                                                          ^~~~~~~~~~~      
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  12 | <head>
  13 |     <meta charset="UTF8">
  14 |     <title>Encoder64 Blog | How a Script Kiddie Tried to Hack the Unhackable</title>
  15 >     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
                                             ^~~~~~~~~~~~~~~~~~                                                  
  16 | </head>
  17 | <body>
  18 |     <!-- Navigation Bar -->


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  12 | <head>
  13 |     <meta charset="UTF8">
  14 |     <title>Encoder64 Blog | How a Script Kiddie Tried to Hack the Unhackable</title>
  15 >     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
                                                                   ^~~~~~~~~~~~~~~~~~~~~                         
  16 | </head>
  17 | <body>
  18 |     <!-- Navigation Bar -->


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  12 | <head>
  13 |     <meta charset="UTF8">
  14 |     <title>Encoder64 Blog | How a Script Kiddie Tried to Hack the Unhackable</title>
  15 >     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
                                                                                                      ^~~~~~~~~~~
  16 | </head>
  17 | <body>
  18 |     <!-- Navigation Bar -->


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>
  18 >     <!-- Navigation Bar -->
                 ^~~~~~~~~~~      
  19 |     <nav class="navbar navbar-expand-lg navbar-light bg-light">
  20 |     <div class="container">
  21 |         <!-- Navbar content split into two halves with flexbox -->


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 |             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
  25 | 
  26 >             <!-- Right side with navigation links and toggler button -->
                                         ^~~~~~~~~~~                           
  27 |             <div>
  28 |                 <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
  29 |                     <span class="navbar-toggler-icon"></span>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>
  28 >                 <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                                                                                                                ^~~~~~~~~~~~~~~~~~~                                                                                        
  29 |                     <span class="navbar-toggler-icon"></span>
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>
  28 >                 <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                                                                                                                                                   ^~~~~~~~~~~~~~~~~~~                                                     
  29 |                     <span class="navbar-toggler-icon"></span>
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>
  28 >                 <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                                                                                                                                                                                                                ^~~~~~~~~~~
  29 |                     <span class="navbar-toggler-icon"></span>
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  28 |                 <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
  29 |                     <span class="navbar-toggler-icon"></span>
  30 |                 </button>
  31 >                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                                                                                      ^~~~~~~~~~~~~~~~~~~
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  45 |         <div class="container">
  46 |             <div class="text-center my-5">
  47 |                 <h1 class="fw-bolder">
  48 >                     How a Script Kiddie Tried to Hack the Unhackable                </h1>
                                                                  ^~~~~~~~~~~                   
  49 |                 <p class="lead mb-3">
  50 |                     A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.                </p>
  51 |             </div>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  47 |                 <h1 class="fw-bolder">
  48 |                     How a Script Kiddie Tried to Hack the Unhackable                </h1>
  49 |                 <p class="lead mb-3">
  50 >                     A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.                </p>
                                                                                                        ^~~~~~~~~~~~~~                   
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 |                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  61 |             <!-- Blog Entries Column -->
  62 |             <div class="col-md-8">
  63 |                 <div class="container mt-5">
  64 >     <img style="max-height: 600px;" src="static/images/script_kiddie.jpg"  class="img-fluid mb-4">
                                                 ^~~~~~~~~~~~~~~~~~~~~                                   
  65 |     <p>
  66 |         In the vast, echoing chambers of the internet, there lurks a variety of creatures. Today, let's talk about one of the lesser, yet noisily annoying entities: the script kiddie. Oh, and not just any kiddie—a wannabe cyberpunk who thought they could tango with Encoder64 using a textbook LFI trick. Cute, right?
  67 |     </p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  71 |     </p>
  72 |     <h2>Script Kiddie's Folly</h2>
  73 |     <p>
  74 >         Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
                                                                                                                                                    ^~~~~~~~~~~                                                                                                                                                                                                                        
  75 |     </p>
  76 |     <p>
  77 |         Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  71 |     </p>
  72 |     <h2>Script Kiddie's Folly</h2>
  73 |     <p>
  74 >         Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
                                                                                                                                                                   ^~~~~~~~~~~~~~                                                                                                                                                                                                      
  75 |     </p>
  76 |     <p>
  77 |         Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  74 |         Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
  75 |     </p>
  76 |     <p>
  77 >         Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.
                                                      ^~~~~~~~~~~~                                                                                                                                                                                                                                                               
  78 |     </p>
  79 |     <h2>Philosophy of a Hacker</h2>
  80 |     <p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  74 |         Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
  75 |     </p>
  76 |     <p>
  77 >         Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.
                                                                                                                                                                                       ^~~~~~~~~~~~~~                                                                                                                            
  78 |     </p>
  79 |     <h2>Philosophy of a Hacker</h2>
  80 |     <p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  74 |         Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
  75 |     </p>
  76 |     <p>
  77 >         Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.
                                                                                                                                                                                                         ^~~~~~~~~~~~                                                                                                            
  78 |     </p>
  79 |     <h2>Philosophy of a Hacker</h2>
  80 |     <p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  74 |         Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
  75 |     </p>
  76 |     <p>
  77 >         Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.
                                                                                                                                                                                                                                                                                                                 ^~~~~~~~~~~     
  78 |     </p>
  79 |     <h2>Philosophy of a Hacker</h2>
  80 |     <p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  76 |     <p>
  77 |         Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.
  78 |     </p>
  79 >     <h2>Philosophy of a Hacker</h2>
                ^~~~~~~~~~~               
  80 |     <p>
  81 |         While I craft digital shields and wield binary swords, I also preach and practice the ethical creed. My battlefield is strewn with the fallen scripts and broken codes of those who oppose the sanctity of the internet, yet I stand not as a destroyer, but as a protector.
  82 |     </p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  78 |     </p>
  79 |     <h2>Philosophy of a Hacker</h2>
  80 |     <p>
  81 >         While I craft digital shields and wield binary swords, I also preach and practice the ethical creed. My battlefield is strewn with the fallen scripts and broken codes of those who oppose the sanctity of the internet, yet I stand not as a destroyer, but as a protector.
                                                                                                                        ^~~~~~~~~~~~                                                                                                                                                       
  82 |     </p>
  83 |     <h2>Lessons Learned?</h2>
  84 |     <p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  82 |     </p>
  83 |     <h2>Lessons Learned?</h2>
  84 |     <p>
  85 >         What can we learn from PwnZilla123's misadventure? First, if you aim at kings, you best not miss. Second, real hacking isn't something you can learn from an online crash course or get with a tool you downloaded from some shady corner of the internet.
                                       ^~~~~~~~~~~~                                                                                                                                                                                                                      
  86 |     </p>
  87 |     <h2>Legacy and Future</h2>
  88 |     <p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  82 |     </p>
  83 |     <h2>Lessons Learned?</h2>
  84 |     <p>
  85 >         What can we learn from PwnZilla123's misadventure? First, if you aim at kings, you best not miss. Second, real hacking isn't something you can learn from an online crash course or get with a tool you downloaded from some shady corner of the internet.
                                                     ^~~~~~~~~~~~~                                                                                                                                                                                                       
  86 |     </p>
  87 |     <h2>Legacy and Future</h2>
  88 |     <p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  82 |     </p>
  83 |     <h2>Lessons Learned?</h2>
  84 |     <p>
  85 >         What can we learn from PwnZilla123's misadventure? First, if you aim at kings, you best not miss. Second, real hacking isn't something you can learn from an online crash course or get with a tool you downloaded from some shady corner of the internet.
                                                                                                                                                                                                                        ^~~~~~~~~~~                                      
  86 |     </p>
  87 |     <h2>Legacy and Future</h2>
  88 |     <p>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  86 |     </p>
  87 |     <h2>Legacy and Future</h2>
  88 |     <p>
  89 >         As I continue my watch over our digital domains, let this be a lesson to all script kiddies: Encoder64 is watching, always watching. And to the rest of my fellow netizens, sleep soundly. For every PwnZilla123, there's an Encoder64, guarding the gates, one hack at a time.
                                                                                                                                                                                                                     ^~~~~~~~~~~~                                                             
  90 |     </p>
  91 | </div>            </div>
  92 | 


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  97 |         <h5 class="card-header">Search</h5>
  98 |         <div class="card-body">
  99 |             <div class="input-group">
 100 >                 <input type="text" class="form-control" placeholder="Search for...">
                                                                ^~~~~~~~~~~~~              
 101 |                 <span class="input-group-append">
 102 |                     <button class="btn btn-secondary" type="button">Go!</button>
 103 |                 </span>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 105 |         </div>
 106 |     </div>
 107 | 
 108 >     <!-- Categories Widget -->
                 ^~~~~~~~~~~         
 109 |     <div class="card my-4">
 110 |         <h5 class="card-header">Categories</h5>
 111 |         <div class="card-body">


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 107 | 
 108 |     <!-- Categories Widget -->
 109 |     <div class="card my-4">
 110 >         <h5 class="card-header">Categories</h5>
                                        ^~~~~~~~~~~   
 111 |         <div class="card-body">
 112 |             <div class="row">
 113 |                 <div class="col-lg-6">


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 119 |                 </div>
 120 |                 <div class="col-lg-6">
 121 |                     <ul class="list-unstyled mb-0">
 122 >                         <li><a href="#">JavaScript</a></li>
                                                ^~~~~~~~~~~       
 123 |                         <li><a href="#">CSS</a></li>
 124 |                         <li><a href="#">Tutorials</a></li>
 125 |                     </ul>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 132 |     <div class="card my-4">
 133 |         <h5 class="card-header">Live Visitors</h5>
 134 |         <div class="card-body">
 135 >             <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
                                                         ^~~~~~~~~~~~~             
 136 |             <p>Top Countries:</p>
 137 |             <ul id="visitorCountries">
 138 |             </ul>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 134 |         <div class="card-body">
 135 |             <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
 136 |             <p>Top Countries:</p>
 137 >             <ul id="visitorCountries">
                            ^~~~~~~~~~~~~~~~~
 138 |             </ul>
 139 |         </div>
 140 |     </div>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 140 |     </div>
 141 | </div>
 142 | 
 143 > <script type="text/javascript">
                      ^~~~~~~~~~~~~~~~
 144 |     document.addEventListener('DOMContentLoaded', function() {
 145 |         const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
 146 |         


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 141 | </div>
 142 | 
 143 | <script type="text/javascript">
 144 >     document.addEventListener('DOMContentLoaded', function() {
                     ^~~~~~~~~~~~~~~~~                               
 145 |         const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
 146 |         
 147 |         function updateVisitors() {


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 141 | </div>
 142 | 
 143 | <script type="text/javascript">
 144 >     document.addEventListener('DOMContentLoaded', function() {
                                       ^~~~~~~~~~~~~~~~~             
 145 |         const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
 146 |         
 147 |         function updateVisitors() {


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 144 |     document.addEventListener('DOMContentLoaded', function() {
 145 |         const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
 146 |         
 147 >         function updateVisitors() {
                         ^~~~~~~~~~~~~~~  
 148 |             const visitorCount = Math.floor(Math.random() * 500) + 100;
 149 |             document.getElementById('visitorCount').innerText = visitorCount;
 150 |             const selectedCountries = [];


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 145 |         const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
 146 |         
 147 |         function updateVisitors() {
 148 >             const visitorCount = Math.floor(Math.random() * 500) + 100;
                          ^~~~~~~~~~~~~                                       
 149 |             document.getElementById('visitorCount').innerText = visitorCount;
 150 |             const selectedCountries = [];
 151 |             for (let i = 0; i < 3; i++) {


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 146 |         
 147 |         function updateVisitors() {
 148 |             const visitorCount = Math.floor(Math.random() * 500) + 100;
 149 >             document.getElementById('visitorCount').innerText = visitorCount;
                             ^~~~~~~~~~~~~~~                                        
 150 |             const selectedCountries = [];
 151 |             for (let i = 0; i < 3; i++) {
 152 |                 const index = Math.floor(Math.random() * countries.length);


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 146 |         
 147 |         function updateVisitors() {
 148 |             const visitorCount = Math.floor(Math.random() * 500) + 100;
 149 >             document.getElementById('visitorCount').innerText = visitorCount;
                                             ^~~~~~~~~~~~~                          
 150 |             const selectedCountries = [];
 151 |             for (let i = 0; i < 3; i++) {
 152 |                 const index = Math.floor(Math.random() * countries.length);


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 146 |         
 147 |         function updateVisitors() {
 148 |             const visitorCount = Math.floor(Math.random() * 500) + 100;
 149 >             document.getElementById('visitorCount').innerText = visitorCount;
                                                                        ^~~~~~~~~~~~
 150 |             const selectedCountries = [];
 151 |             for (let i = 0; i < 3; i++) {
 152 |                 const index = Math.floor(Math.random() * countries.length);


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 147 |         function updateVisitors() {
 148 |             const visitorCount = Math.floor(Math.random() * 500) + 100;
 149 |             document.getElementById('visitorCount').innerText = visitorCount;
 150 >             const selectedCountries = [];
                          ^~~~~~~~~~~~~~~~~~    
 151 |             for (let i = 0; i < 3; i++) {
 152 |                 const index = Math.floor(Math.random() * countries.length);
 153 |                 if (!selectedCountries.includes(countries[index])) {


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 150 |             const selectedCountries = [];
 151 |             for (let i = 0; i < 3; i++) {
 152 |                 const index = Math.floor(Math.random() * countries.length);
 153 >                 if (!selectedCountries.includes(countries[index])) {
                             ^~~~~~~~~~~~~~~~~~                            
 154 |                     selectedCountries.push(countries[index]);
 155 |                 }
 156 |             }


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 151 |             for (let i = 0; i < 3; i++) {
 152 |                 const index = Math.floor(Math.random() * countries.length);
 153 |                 if (!selectedCountries.includes(countries[index])) {
 154 >                     selectedCountries.push(countries[index]);
                            ^~~~~~~~~~~~~~~~~~                      
 155 |                 }
 156 |             }
 157 |             const ul = document.getElementById('visitorCountries');


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 154 |                     selectedCountries.push(countries[index]);
 155 |                 }
 156 |             }
 157 >             const ul = document.getElementById('visitorCountries');
                                        ^~~~~~~~~~~~~~~                   
 158 |             ul.innerHTML = "";
 159 |             selectedCountries.forEach(country => {
 160 |                 const li = document.createElement('li');


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 154 |                     selectedCountries.push(countries[index]);
 155 |                 }
 156 |             }
 157 >             const ul = document.getElementById('visitorCountries');
                                                        ^~~~~~~~~~~~~~~~~ 
 158 |             ul.innerHTML = "";
 159 |             selectedCountries.forEach(country => {
 160 |                 const li = document.createElement('li');


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 156 |             }
 157 |             const ul = document.getElementById('visitorCountries');
 158 |             ul.innerHTML = "";
 159 >             selectedCountries.forEach(country => {
                    ^~~~~~~~~~~~~~~~~~                   
 160 |                 const li = document.createElement('li');
 161 |                 li.innerText = country;
 162 |                 ul.appendChild(li);


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 157 |             const ul = document.getElementById('visitorCountries');
 158 |             ul.innerHTML = "";
 159 |             selectedCountries.forEach(country => {
 160 >                 const li = document.createElement('li');
                                            ^~~~~~~~~~~~~~     
 161 |                 li.innerText = country;
 162 |                 ul.appendChild(li);
 163 |             });


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 159 |             selectedCountries.forEach(country => {
 160 |                 const li = document.createElement('li');
 161 |                 li.innerText = country;
 162 >                 ul.appendChild(li);
                           ^~~~~~~~~~~~   
 163 |             });
 164 |         }
 165 |         updateVisitors();


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 162 |                 ul.appendChild(li);
 163 |             });
 164 |         }
 165 >         updateVisitors();
                ^~~~~~~~~~~~~~~ 
 166 |         setInterval(updateVisitors, 5000);
 167 |     });
 168 | </script>        </div>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 163 |             });
 164 |         }
 165 |         updateVisitors();
 166 >         setInterval(updateVisitors, 5000);
                ^~~~~~~~~~~~                     
 167 |     });
 168 | </script>        </div>
 169 |     </div>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 163 |             });
 164 |         }
 165 |         updateVisitors();
 166 >         setInterval(updateVisitors, 5000);
                            ^~~~~~~~~~~~~~~      
 167 |     });
 168 | </script>        </div>
 169 |     </div>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 168 | </script>        </div>
 169 |     </div>
 170 | 
 171 >     <!-- Bootstrap core JavaScript -->
                                ^~~~~~~~~~~  
 172 |     <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
 173 | 
 174 | </body>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 169 |     </div>
 170 | 
 171 |     <!-- Bootstrap core JavaScript -->
 172 >     <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
                                              ^~~~~~~~~~~~~~~~~~                                               
 173 | 
 174 | </body>
 175 | </html>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
 169 |     </div>
 170 | 
 171 |     <!-- Bootstrap core JavaScript -->
 172 >     <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
                                                                    ^~~~~~~~~~~~~~~~~~~~                       
 173 | 
 174 | </body>
 175 | </html>


--- Request #2 ---
Path: /post.php?id=Introduction-to-Machine-Learning.php
Status: 200
Size: 7596 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 03:07:39 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7596


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Introduction to Machine Learning</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Introduction to Machine Learning                </h1>
                <p class="lead mb-3">
                    Exploring the basics of machine learning and its applications.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>Introduction to Machine Learning</h1>
    <img style="max-height: 600px;" src="static/images/ML.webp"  class="img-fluid mb-4">
    <p>
        Machine Learning (ML) is a fascinating subset of artificial technology that empowers software applications to predict outcomes more accurately without direct human input. ML algorithms analyze historical data to forecast new results, continually learning and adapting.
    </password>
    <p>
        Recommendation systems are a prime example of machine learning applications. Major companies like Netflix and Amazon implement ML to tailor their services to individual tastes based on user history.
    </p>

    <h2>Core Components of Machine Learning</h2>
    <p>
        The core of machine learning involves supervised, unsupervised, and reinforcement learning:
        <ul>
            <li><strong>Supervised Learning:</strong> The model is trained on labeled data, learning to predict outputs from inputs.</li>
            <li><strong>Unsupervised Learning:</strong> The model identifies patterns and relationships in datasets without any labels.</li>
            <li><strong>Reinforcement Learning:</strong> Models learn to make decisions by receiving rewards for successful actions.</li>
        </ul>
    </p>
    <img style="max-height: 600px;" src="static/images/ML-2.webp"  class="img-fluid mb-4">

    <h2>Practical Applications</h2>
    <p>
        Beyond recommendations, ML has transformative applications across many sectors:
        <ul>
            <li><strong>Healthcare:</strong> From diagnosing diseases faster to predicting patient outcomes, ML is revolutionizing medicine.</li>
            <li><strong>Finance:</strong> ML drives algorithms for real-time fraud detection, risk assessment, and automated trading.</li>
            <li><strong>Autonomous Vehicles:</strong> Self-driving cars use ML to navigate safely by interpreting sensor data in real time.</li>
        </ul>
    </p>

    <h2>Future Prospects</h2>
    <p>
        As ML technology evolves, its potential applications seem limitless, promising even greater integration into daily life and various industries.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">
  14 >     <title>Encoder64 Blog | Introduction to Machine Learning</title>
                                    ^~~~~~~~~~~~~                          
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  12 | <head>
  13 |     <meta charset="UTF8">
  14 |     <title>Encoder64 Blog | Introduction to Machine Learning</title>
  15 >     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
                                             ^~~~~~~~~~~~~~~~~~                                                  
  16 | </head>
  17 | <body>
  18 |     <!-- Navigation Bar -->


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  12 | <head>
  13 |     <meta charset="UTF8">
  14 |     <title>Encoder64 Blog | Introduction to Machine Learning</title>
  15 >     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
                                                                   ^~~~~~~~~~~~~~~~~~~~~                         
  16 | </head>
  17 | <body>
  18 |     <!-- Navigation Bar -->


Regexp Match [[A-Za-z0-9+/]{10,}={0,2}]:
  12 | <head>
  13 |     <meta charset="UTF8">
  14 |     <title>Encoder64 Blog | Introduction to Machine Learning</title>
  15 >     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
                                   
... (output truncated at 50000 bytes, see full results in saved file)
[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /post.php?id=ScriptKiddie.php                      200      7971      
[info] 2      /post.php?id=Introduction-to-Machine-Learning...   200      7596      
[info] 3      /post.php?id=EternalBlue.php                       200      7322      
[info] 4      /post.php?id=The-Importance-of-Cybersecurity.php   200      7708      
[info] 5      /post.php?id=Advances-in-Renewable-Energy.php      200      7709      
[info] 6      /index.php                                         200      9213      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
