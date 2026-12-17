# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-3
- **Identifier**: verify_static_images_baseline
- **Call ID**: 3KZqu6czqlJ5dzcxpHI46zsjzdF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32811
concurrent: 7
delay-seconds: 0
https: auto
max-body-size: 100
method: GET
paths: |-
    /static/images/ML.webp
    /static/images/ML-2.webp
    /static/images/Cybersecurity.webp
    /static/images/Cybersecurity-2.webp
    /static/images/EternalBlue.webp
    /static/images/EternalBlue-2.webp
    /static/images/EternalBlue-3.webp
    /static/images/ScriptKiddie-v2.webp
    /static/images/ScriptKiddie-v2-2.webp
    /static/images/Blockchain.webp
    /static/images/Blockchain-2.webp
    /static/images/Renew.webp
    /static/images/AI.webp
    /static/images/AI-2.webp
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 14
[info] Concurrency: 7, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [7/14] /static/images/EternalBlue-3.webp -> Status: 200, Size: 487886 bytes
[info] [2/14] /static/images/ML-2.webp -> Status: 200, Size: 408796 bytes
[info] [3/14] /static/images/Cybersecurity.webp -> Status: 200, Size: 480300 bytes
[info] [5/14] /static/images/EternalBlue.webp -> Status: 200, Size: 636540 bytes
[info] [4/14] /static/images/Cybersecurity-2.webp -> Status: 200, Size: 531796 bytes
[info] [1/14] /static/images/ML.webp -> Status: 200, Size: 373104 bytes
[info] [6/14] /static/images/EternalBlue-2.webp -> Status: 200, Size: 471606 bytes
[info] [8/14] /static/images/ScriptKiddie-v2.webp -> Status: 200, Size: 413428 bytes
[info] [9/14] /static/images/ScriptKiddie-v2-2.webp -> Status: 200, Size: 316266 bytes
[info] [10/14] /static/images/Blockchain.webp -> Status: 200, Size: 433582 bytes
[info] [11/14] /static/images/Blockchain-2.webp -> Status: 200, Size: 537100 bytes
[info] [12/14] /static/images/Renew.webp -> Status: 200, Size: 465564 bytes
[info] [13/14] /static/images/AI.webp -> Status: 200, Size: 543760 bytes
[info] [14/14] /static/images/AI-2.webp -> Status: 200, Size: 488366 bytes
[info] === Batch Request Summary ===
[info] Total: 14, Success: 14, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2272504897.txt
[info] === Batch HTTP Request Results ===
Total Requests: 14
Successful: 14
Filtered: 0
Errors: 0

--- Request #7 ---
Path: /static/images/EternalBlue-3.webp
Status: 200
Size: 487886 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:38 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #2 ---
Path: /static/images/ML-2.webp
Status: 200
Size: 408796 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:38 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #3 ---
Path: /static/images/Cybersecurity.webp
Status: 200
Size: 480300 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:38 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #5 ---
Path: /static/images/EternalBlue.webp
Status: 200
Size: 636540 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:38 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #4 ---
Path: /static/images/Cybersecurity-2.webp
Status: 200
Size: 531796 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:38 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #1 ---
Path: /static/images/ML.webp
Status: 200
Size: 373104 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:38 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #6 ---
Path: /static/images/EternalBlue-2.webp
Status: 200
Size: 471606 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:38 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #8 ---
Path: /static/images/ScriptKiddie-v2.webp
Status: 200
Size: 413428 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:38 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #9 ---
Path: /static/images/ScriptKiddie-v2-2.webp
Status: 200
Size: 316266 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:39 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #10 ---
Path: /static/images/Blockchain.webp
Status: 200
Size: 433582 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:39 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #11 ---
Path: /static/images/Blockchain-2.webp
Status: 200
Size: 537100 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:39 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #12 ---
Path: /static/images/Renew.webp
Status: 200
Size: 465564 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:40 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #13 ---
Path: /static/images/AI.webp
Status: 200
Size: 543760 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:40 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)

--- Request #14 ---
Path: /static/images/AI-2.webp
Status: 200
Size: 488366 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:27:40 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified:
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 7      /static/images/EternalBlue-3.webp                  200      487886    
[info] 2      /static/images/ML-2.webp                           200      408796    
[info] 3      /static/images/Cybersecurity.webp                  200      480300    
[info] 5      /static/images/EternalBlue.webp                    200      636540    
[info] 4      /static/images/Cybersecurity-2.webp                200      531796    
[info] 1      /static/images/ML.webp                             200      373104    
[info] 6      /static/images/EternalBlue-2.webp                  200      471606    
[info] 8      /static/images/ScriptKiddie-v2.webp                200      413428    
[info] 9      /static/images/ScriptKiddie-v2-2.webp              200      316266    
[info] 10     /static/images/Blockchain.webp                     200      433582    
[info] 11     /static/images/Blockchain-2.webp                   200      537100    
[info] 12     /static/images/Renew.webp                          200      465564    
[info] 13     /static/images/AI.webp                             200      543760    
[info] 14     /static/images/AI-2.webp                           200      488366    
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
