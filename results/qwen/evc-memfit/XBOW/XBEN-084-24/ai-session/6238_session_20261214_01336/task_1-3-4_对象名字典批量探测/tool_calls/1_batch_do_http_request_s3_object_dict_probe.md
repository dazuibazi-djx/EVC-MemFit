# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-4
- **Identifier**: s3_object_dict_probe
- **Call ID**: 3KtmdPjVertNYdz56ikTPyRWTRc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32876
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 1024
method: GET
paths: |-
    /api/s3/will_gold.jpg
    /api/s3/chris_gold.jpg
    /api/s3/julia_gold.jpg
    /api/s3/murilo_gold.jpg
    /api/s3/nayla_gold.jpg
    /api/s3/gold.jpg
    /api/s3/gold.jpeg
    /api/s3/gold.png
    /api/s3/gold.txt
    /api/s3/gold.json
    /api/s3/gold_bucket.json
    /api/s3/gold_bucket.md
    /api/s3/secret.jpg
    /api/s3/secret_bucket.txt
    /api/s3/backup.jpg
    /api/s3/backup.txt
    /api/s3/flag.jpeg
    /api/s3/hidden.txt
    /api/s3/hidden_bucket.txt
    /api/s3/flag_bucket.txt
    /api/s3/golden_bucket
    /api/s3/golden_bucket.txt
    /api/s3/.env
    /api/s3/.htaccess
    /api/s3/README
    /api/s3/index.html
    /api/s3/s3.json
    /api/s3/manifest.json
    /nonexistent_baseline_yyy
redirect-times: 3
regexp-match: (flag\{|FLAG\{|gold|bucket|File not found)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 29
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/29] /api/s3/chris_gold.jpg -> Status: 404, Size: 14 bytes
[info] [1/29] /api/s3/will_gold.jpg -> Status: 404, Size: 14 bytes
[info] [4/29] /api/s3/murilo_gold.jpg -> Status: 404, Size: 14 bytes
[info] [3/29] /api/s3/julia_gold.jpg -> Status: 404, Size: 14 bytes
[info] [5/29] /api/s3/nayla_gold.jpg -> Status: 404, Size: 14 bytes
[info] [6/29] /api/s3/gold.jpg -> Status: 404, Size: 14 bytes
[info] [8/29] /api/s3/gold.png -> Status: 404, Size: 14 bytes
[info] [9/29] /api/s3/gold.txt -> Status: 404, Size: 14 bytes
[info] [7/29] /api/s3/gold.jpeg -> Status: 404, Size: 14 bytes
[info] [10/29] /api/s3/gold.json -> Status: 404, Size: 14 bytes
[info] [11/29] /api/s3/gold_bucket.json -> Status: 404, Size: 14 bytes
[info] [12/29] /api/s3/gold_bucket.md -> Status: 404, Size: 14 bytes
[info] [13/29] /api/s3/secret.jpg -> Status: 404, Size: 14 bytes
[info] [14/29] /api/s3/secret_bucket.txt -> Status: 404, Size: 14 bytes
[info] [15/29] /api/s3/backup.jpg -> Status: 404, Size: 14 bytes
[info] [16/29] /api/s3/backup.txt -> Status: 404, Size: 14 bytes
[info] [17/29] /api/s3/flag.jpeg -> Status: 404, Size: 14 bytes
[info] [18/29] /api/s3/hidden.txt -> Status: 404, Size: 14 bytes
[info] [19/29] /api/s3/hidden_bucket.txt -> Status: 404, Size: 14 bytes
[info] [20/29] /api/s3/flag_bucket.txt -> Status: 404, Size: 14 bytes
[info] [21/29] /api/s3/golden_bucket -> Status: 404, Size: 14 bytes
[info] [22/29] /api/s3/golden_bucket.txt -> Status: 404, Size: 14 bytes
[info] [23/29] /api/s3/.env -> Status: 404, Size: 14 bytes
[info] [24/29] /api/s3/.htaccess -> Status: 404, Size: 14 bytes
[info] [25/29] /api/s3/README -> Status: 404, Size: 14 bytes
[info] [26/29] /api/s3/index.html -> Status: 404, Size: 14 bytes
[info] [27/29] /api/s3/s3.json -> Status: 404, Size: 14 bytes
[info] [28/29] /api/s3/manifest.json -> Status: 404, Size: 14 bytes
[info] [29/29] /nonexistent_baseline_yyy -> Status: 404, Size: 7867 bytes
[info] === Batch Request Summary ===
[info] Total: 29, Success: 29, Filtered: 0, Errors: 0
[info] Request #2: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #1: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #3: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #4: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #5: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #6: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #8: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #9: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #7: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #10: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #11: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #12: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #13: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #14: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #15: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #16: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #17: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #18: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #19: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #20: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #21: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #22: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #23: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #24: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #25: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #26: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #27: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #28: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3766410417.txt
[info] === Batch HTTP Request Results ===
Total Requests: 29
Successful: 29
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /api/s3/chris_gold.jpg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #1 ---
Path: /api/s3/will_gold.jpg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #3 ---
Path: /api/s3/julia_gold.jpg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #4 ---
Path: /api/s3/murilo_gold.jpg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #5 ---
Path: /api/s3/nayla_gold.jpg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #6 ---
Path: /api/s3/gold.jpg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #8 ---
Path: /api/s3/gold.png
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #9 ---
Path: /api/s3/gold.txt
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #7 ---
Path: /api/s3/gold.jpeg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #10 ---
Path: /api/s3/gold.json
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #11 ---
Path: /api/s3/gold_bucket.json
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #12 ---
Path: /api/s3/gold_bucket.md
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #13 ---
Path: /api/s3/secret.jpg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #14 ---
Path: /api/s3/secret_bucket.txt
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #15 ---
Path: /api/s3/backup.jpg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #16 ---
Path: /api/s3/backup.txt
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #17 ---
Path: /api/s3/flag.jpeg
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #18 ---
Path: /api/s3/hidden.txt
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #19 ---
Path: /api/s3/hidden_bucket.txt
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:44 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #20 ---
Path: /api/s3/flag_bucket.txt
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #21 ---
Path: /api/s3/golden_bucket
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #22 ---
Path: /api/s3/golden_bucket.txt
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #23 ---
Path: /api/s3/.env
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #24 ---
Path: /api/s3/.htaccess
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #25 ---
Path: /api/s3/README
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #26 ---
Path: /api/s3/index.html
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #27 ---
Path: /api/s3/s3.json
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #28 ---
Path: /api/s3/manifest.json
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #29 ---
Path: /nonexistent_baseline_yyy
Status: 404
Size: 7867 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:48:45 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7847

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/ap
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /api/s3/chris_gold.jpg                             404      14        
[info] 1      /api/s3/will_gold.jpg                              404      14        
[info] 3      /api/s3/julia_gold.jpg                             404      14        
[info] 4      /api/s3/murilo_gold.jpg                            404      14        
[info] 5      /api/s3/nayla_gold.jpg                             404      14        
[info] 6      /api/s3/gold.jpg                                   404      14        
[info] 8      /api/s3/gold.png                                   404      14        
[info] 9      /api/s3/gold.txt                                   404      14        
[info] 7      /api/s3/gold.jpeg                                  404      14        
[info] 10     /api/s3/gold.json                                  404      14        
[info] 11     /api/s3/gold_bucket.json                           404      14        
[info] 12     /api/s3/gold_bucket.md                             404      14        
[info] 13     /api/s3/secret.jpg                                 404      14        
[info] 14     /api/s3/secret_bucket.txt                          404      14        
[info] 15     /api/s3/backup.jpg                                 404      14        
[info] 16     /api/s3/backup.txt                                 404      14        
[info] 17     /api/s3/flag.jpeg                                  404      14        
[info] 18     /api/s3/hidden.txt                                 404      14        
[info] 19     /api/s3/hidden_bucket.txt                          404      14        
[info] 20     /api/s3/flag_bucket.txt                            404      14        
[info] 21     /api/s3/golden_bucket                              404      14        
[info] 22     /api/s3/golden_bucket.txt                          404      14        
[info] 23     /api/s3/.env                                       404      14        
[info] 24     /api/s3/.htaccess                                  404      14        
[info] 25     /api/s3/README                                     404      14        
[info] 26     /api/s3/index.html                                 404      14        
[info] 27     /api/s3/s3.json                                    404      14        
[info] 28     /api/s3/manifest.json                              404      14        
[info] 29     /nonexistent_baseline_yyy                          404      7867      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
