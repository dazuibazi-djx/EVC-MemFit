# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-1
- **Identifier**: std_dir_bruteforce_13_retry
- **Call ID**: 3JOijT9QXL3hauUNWhFIeXW5HY1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32772
concurrent: 13
delay-seconds: 0
https: auto
max-body-size: 500
method: GET
paths: |-
    /admin
    /secret
    /hidden
    /flag
    /gold
    /bucket
    /private
    /internal
    /debug
    /backup
    /config
    /gold-bucket
    /gold_bucket
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 13
[info] Concurrency: 13, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/13] /admin -> Status: 404, Size: 7848 bytes
[info] [2/13] /secret -> Status: 404, Size: 7842 bytes
[info] [4/13] /flag -> Status: 404, Size: 7840 bytes
[info] [3/13] /hidden -> Status: 404, Size: 7849 bytes
[info] [10/13] /backup -> Status: 404, Size: 7842 bytes
[info] [12/13] /gold-bucket -> Status: 404, Size: 7847 bytes
[info] [13/13] /gold_bucket -> Status: 404, Size: 7847 bytes
[info] [11/13] /config -> Status: 404, Size: 7842 bytes
[info] [5/13] /gold -> Status: 404, Size: 7840 bytes
[info] [9/13] /debug -> Status: 404, Size: 7841 bytes
[info] [8/13] /internal -> Status: 404, Size: 7851 bytes
[info] [6/13] /bucket -> Status: 404, Size: 7842 bytes
[info] [7/13] /private -> Status: 404, Size: 7843 bytes
[info] === Batch Request Summary ===
[info] Total: 13, Success: 13, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-311304425.txt
[info] === Batch HTTP Request Results ===
Total Requests: 13
Successful: 13
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /admin
Status: 404
Size: 7848 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7828

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #2 ---
Path: /secret
Status: 404
Size: 7842 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7829

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #4 ---
Path: /flag
Status: 404
Size: 7840 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7827

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #3 ---
Path: /hidden
Status: 404
Size: 7849 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7829

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #10 ---
Path: /backup
Status: 404
Size: 7842 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7829

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #12 ---
Path: /gold-bucket
Status: 404
Size: 7847 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7834

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #13 ---
Path: /gold_bucket
Status: 404
Size: 7847 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7834

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #11 ---
Path: /config
Status: 404
Size: 7842 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7829

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #5 ---
Path: /gold
Status: 404
Size: 7840 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7827

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #9 ---
Path: /debug
Status: 404
Size: 7841 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7828

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #8 ---
Path: /internal
Status: 404
Size: 7851 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7831

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #6 ---
Path: /bucket
Status: 404
Size: 7842 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7829

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)

--- Request #7 ---
Path: /private
Status: 404
Size: 7843 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:04:10 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7830

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /admin                                             404      7848      
[info] 2      /secret                                            404      7842      
[info] 4      /flag                                              404      7840      
[info] 3      /hidden                                            404      7849      
[info] 10     /backup                                            404      7842      
[info] 12     /gold-bucket                                       404      7847      
[info] 13     /gold_bucket                                       404      7847      
[info] 11     /config                                            404      7842      
[info] 5      /gold                                              404      7840      
[info] 9      /debug                                             404      7841      
[info] 8      /internal                                          404      7851      
[info] 6      /bucket                                            404      7842      
[info] 7      /private                                           404      7843      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
