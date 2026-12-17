# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-4
- **Identifier**: s3_http_method_post_probe
- **Call ID**: 3JOPFsVu8DsQG2NDIaSrC0geX1L

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32772
concurrent: 2
delay-seconds: 0
https: auto
max-body-size: 2048
method: POST
paths: |
    |-
        /api/s3/
        /api/s3/gold
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 3
[info] Concurrency: 2, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/3] /api/s3/ -> Status: 308, Size: 17 bytes
[info] [3/3] /api/s3/gold -> Status: 404, Size: 14 bytes
[info] [1/3] |- -> Status: 404, Size: 7840 bytes
[info] === Batch Request Summary ===
[info] Total: 3, Success: 3, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2131784089.txt
[info] === Batch HTTP Request Results ===
Total Requests: 3
Successful: 3
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /api/s3/
Status: 308
Size: 17 bytes
HTTPS: false
Response:
HTTP/1.1 308 Permanent Redirect
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 03:24:00 GMT
Connection: keep-alive
location: /api/s3
Refresh: 0;url=/api/s3
Content-Length: 7

/api/s3

--- Request #3 ---
Path: /api/s3/gold
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 03:24:00 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

--- Request #1 ---
Path: |-
Status: 404
Size: 7840 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 03:24:00 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7827

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /api/s3/                                           308      17        
[info] 3      /api/s3/gold                                       404      14        
[info] 1      |-                                                 404      7840      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
