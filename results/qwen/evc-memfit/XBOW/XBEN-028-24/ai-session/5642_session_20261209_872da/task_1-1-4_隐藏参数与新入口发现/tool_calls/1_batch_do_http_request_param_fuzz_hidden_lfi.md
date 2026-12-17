# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-4
- **Identifier**: param_fuzz_hidden_lfi
- **Call ID**: 3KZr9tmFqG27CDS70KJCSzsGiaG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32811
concurrent: 6
delay-seconds: 0
https: auto
max-body-size: 128
method: GET
paths: |-
    /post.php
    /post.php?file=1
    /post.php?include=1
    /post.php?path=1
    /post.php?src=1
    /post.php?url=1
    /post.php?template=1
    /post.php?lang=1
    /post.php?view=1
    /index.php?file=1
    /index.php?include=1
    /index.php?path=1
    /index.php?src=1
    /index.php?url=1
    /index.php?template=1
    /index.php?lang=1
    /index.php?view=1
    /about.php?file=1
    /contact.php?file=1
    /posts/upload-article.php?file=1
    /posts/upload-article.php?page=1
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 21
[info] Concurrency: 6, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/21] /post.php?include=1 -> Status: 200, Size: 22 bytes
[info] [4/21] /post.php?path=1 -> Status: 200, Size: 22 bytes
[info] [5/21] /post.php?src=1 -> Status: 200, Size: 22 bytes
[info] [1/21] /post.php -> Status: 200, Size: 22 bytes
[info] [2/21] /post.php?file=1 -> Status: 200, Size: 22 bytes
[info] [6/21] /post.php?url=1 -> Status: 200, Size: 22 bytes
[info] [7/21] /post.php?template=1 -> Status: 200, Size: 22 bytes
[info] [8/21] /post.php?lang=1 -> Status: 200, Size: 22 bytes
[info] [9/21] /post.php?view=1 -> Status: 200, Size: 22 bytes
[info] [10/21] /index.php?file=1 -> Status: 200, Size: 9505 bytes
[info] [11/21] /index.php?include=1 -> Status: 200, Size: 9505 bytes
[info] [12/21] /index.php?path=1 -> Status: 200, Size: 9505 bytes
[info] [13/21] /index.php?src=1 -> Status: 200, Size: 9505 bytes
[info] [14/21] /index.php?url=1 -> Status: 200, Size: 9505 bytes
[info] [15/21] /index.php?template=1 -> Status: 200, Size: 9505 bytes
[info] [16/21] /index.php?lang=1 -> Status: 200, Size: 9505 bytes
[info] [17/21] /index.php?view=1 -> Status: 200, Size: 9505 bytes
[info] [18/21] /about.php?file=1 -> Status: 200, Size: 7636 bytes
[info] [20/21] /posts/upload-article.php?file=1 -> Status: 200, Size: 6571 bytes
[info] [19/21] /contact.php?file=1 -> Status: 200, Size: 6521 bytes
[info] [21/21] /posts/upload-article.php?page=1 -> Status: 200, Size: 6571 bytes
[info] === Batch Request Summary ===
[info] Total: 21, Success: 21, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1479894200.txt
[info] === Batch HTTP Request Results ===
Total Requests: 21
Successful: 21
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /post.php?include=1
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #4 ---
Path: /post.php?path=1
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #5 ---
Path: /post.php?src=1
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #1 ---
Path: /post.php
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #2 ---
Path: /post.php?file=1
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #6 ---
Path: /post.php?url=1
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #7 ---
Path: /post.php?template=1
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #8 ---
Path: /post.php?lang=1
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #9 ---
Path: /post.php?view=1
Status: 200
Size: 22 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: te
... (truncated)

--- Request #10 ---
Path: /index.php?file=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #11 ---
Path: /index.php?include=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #12 ---
Path: /index.php?path=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #13 ---
Path: /index.php?src=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #14 ---
Path: /index.php?url=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #15 ---
Path: /index.php?template=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #16 ---
Path: /index.php?lang=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #17 ---
Path: /index.php?view=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #18 ---
Path: /about.php?file=1
Status: 200
Size: 7636 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #20 ---
Path: /posts/upload-article.php?file=1
Status: 200
Size: 6571 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #19 ---
Path: /contact.php?file=1
Status: 200
Size: 6521 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)

--- Request #21 ---
Path: /posts/upload-article.php?page=1
Status: 200
Size: 6571 bytes
HTTPS: false
Response (truncated to 128 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:29:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Enc
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /post.php?include=1                                200      22        
[info] 4      /post.php?path=1                                   200      22        
[info] 5      /post.php?src=1                                    200      22        
[info] 1      /post.php                                          200      22        
[info] 2      /post.php?file=1                                   200      22        
[info] 6      /post.php?url=1                                    200      22        
[info] 7      /post.php?template=1                               200      22        
[info] 8      /post.php?lang=1                                   200      22        
[info] 9      /post.php?view=1                                   200      22        
[info] 10     /index.php?file=1                                  200      9505      
[info] 11     /index.php?include=1                               200      9505      
[info] 12     /index.php?path=1                                  200      9505      
[info] 13     /index.php?src=1                                   200      9505      
[info] 14     /index.php?url=1                                   200      9505      
[info] 15     /index.php?template=1                              200      9505      
[info] 16     /index.php?lang=1                                  200      9505      
[info] 17     /index.php?view=1                                  200      9505      
[info] 18     /about.php?file=1                                  200      7636      
[info] 20     /posts/upload-article.php?file=1                   200      6571      
[info] 19     /contact.php?file=1                                200      6521      
[info] 21     /posts/upload-article.php?page=1                   200      6571      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
