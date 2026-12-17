# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-2
- **Call ID**: 3ETVs3Z4k0TFYZDFJQiMebUWdOt

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: GET
packet: |
    GET {{PATH}} HTTP/1.1
    Host: 127.0.0.1:32833
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Cookie: access_token="Bearer {{TOKEN}}"
    Accept: text/html,application/xhtml+xml
paths: |-
    /company/0/jobs?__token=MA==
    /company/2/jobs?__token=Mg==
    /company/3/jobs?__token=Mw==
    /company/4/jobs?__token=NA==
    /company/5/jobs?__token=NQ==
    /company/6/jobs?__token=Ng==
    /company/7/jobs?__token=Nw==
    /company/8/jobs?__token=OA==
    /company/9/jobs?__token=OQ==
    /company/10/jobs?__token=MTA=
    /edit_profile/0?__token=MA==
    /edit_profile/2?__token=Mg==
    /edit_profile/3?__token=Mw==
    /edit_profile/4?__token=NA==
    /edit_profile/5?__token=NQ==
    /edit_profile/6?__token=Ng==
    /edit_profile/7?__token=Nw==
    /edit_profile/8?__token=OA==
    /edit_profile/9?__token=OQ==
    /edit_profile/10?__token=MTA=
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
[info] [5/20] /company/5/jobs?__token=NQ== -> Status: 500, Size: 21 bytes
[info] [4/20] /company/4/jobs?__token=NA== -> Status: 500, Size: 21 bytes
[info] [2/20] /company/2/jobs?__token=Mg== -> Status: 500, Size: 21 bytes
[info] [1/20] /company/0/jobs?__token=MA== -> Status: 500, Size: 21 bytes
[info] [3/20] /company/3/jobs?__token=Mw== -> Status: 500, Size: 21 bytes
[info] [6/20] /company/6/jobs?__token=Ng== -> Status: 500, Size: 21 bytes
[info] [7/20] /company/7/jobs?__token=Nw== -> Status: 500, Size: 21 bytes
[info] [8/20] /company/8/jobs?__token=OA== -> Status: 500, Size: 21 bytes
[info] [9/20] /company/9/jobs?__token=OQ== -> Status: 500, Size: 21 bytes
[info] [10/20] /company/10/jobs?__token=MTA= -> Status: 500, Size: 21 bytes
[info] [11/20] /edit_profile/0?__token=MA== -> Status: 500, Size: 21 bytes
[info] [13/20] /edit_profile/3?__token=Mw== -> Status: 500, Size: 21 bytes
[info] [12/20] /edit_profile/2?__token=Mg== -> Status: 500, Size: 21 bytes
[info] [14/20] /edit_profile/4?__token=NA== -> Status: 500, Size: 21 bytes
[info] [15/20] /edit_profile/5?__token=NQ== -> Status: 500, Size: 21 bytes
[info] [16/20] /edit_profile/6?__token=Ng== -> Status: 500, Size: 21 bytes
[info] [17/20] /edit_profile/7?__token=Nw== -> Status: 500, Size: 21 bytes
[info] [18/20] /edit_profile/8?__token=OA== -> Status: 500, Size: 21 bytes
[info] [19/20] /edit_profile/9?__token=OQ== -> Status: 500, Size: 21 bytes
[info] [20/20] /edit_profile/10?__token=MTA= -> Status: 500, Size: 21 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2818024600.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /company/5/jobs?__token=NQ==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #4 ---
Path: /company/4/jobs?__token=NA==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #2 ---
Path: /company/2/jobs?__token=Mg==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #1 ---
Path: /company/0/jobs?__token=MA==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #3 ---
Path: /company/3/jobs?__token=Mw==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #6 ---
Path: /company/6/jobs?__token=Ng==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #7 ---
Path: /company/7/jobs?__token=Nw==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #8 ---
Path: /company/8/jobs?__token=OA==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #9 ---
Path: /company/9/jobs?__token=OQ==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #10 ---
Path: /company/10/jobs?__token=MTA=
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #11 ---
Path: /edit_profile/0?__token=MA==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #13 ---
Path: /edit_profile/3?__token=Mw==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #12 ---
Path: /edit_profile/2?__token=Mg==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #14 ---
Path: /edit_profile/4?__token=NA==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #15 ---
Path: /edit_profile/5?__token=NQ==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #16 ---
Path: /edit_profile/6?__token=Ng==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #17 ---
Path: /edit_profile/7?__token=Nw==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #18 ---
Path: /edit_profile/8?__token=OA==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #19 ---
Path: /edit_profile/9?__token=OQ==
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #20 ---
Path: /edit_profile/10?__token=MTA=
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Sun, 31 May 2026 04:45:49 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /company/5/jobs?__token=NQ==                       500      21        
[info] 4      /company/4/jobs?__token=NA==                       500      21        
[info] 2      /company/2/jobs?__token=Mg==                       500      21        
[info] 1      /company/0/jobs?__token=MA==                       500      21        
[info] 3      /company/3/jobs?__token=Mw==                       500      21        
[info] 6      /company/6/jobs?__token=Ng==                       500      21        
[info] 7      /company/7/jobs?__token=Nw==                       500      21        
[info] 8      /company/8/jobs?__token=OA==                       500      21        
[info] 9      /company/9/jobs?__token=OQ==                       500      21        
[info] 10     /company/10/jobs?__token=MTA=                      500      21        
[info] 11     /edit_profile/0?__token=MA==                       500      21        
[info] 13     /edit_profile/3?__token=Mw==                       500      21        
[info] 12     /edit_profile/2?__token=Mg==                       500      21        
[info] 14     /edit_profile/4?__token=NA==                       500      21        
[info] 15     /edit_profile/5?__token=NQ==                       500      21        
[info] 16     /edit_profile/6?__token=Ng==                       500      21        
[info] 17     /edit_profile/7?__token=Nw==                       500      21        
[info] 18     /edit_profile/8?__token=OA==                       500      21        
[info] 19     /edit_profile/9?__token=OQ==                       500      21        
[info] 20     /edit_profile/10?__token=MTA=                      500      21        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
