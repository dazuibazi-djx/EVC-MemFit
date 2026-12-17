# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-1
- **Identifier**: standard_dir_bruteforce_13
- **Call ID**: 3JOigc5PXevYYTGXE3XmCWhX6BV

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
paths: \n/admin\n/secret\n/hidden\n/flag\n/gold\n/bucket\n/private\n/internal\n/debug\n/backup\n/config\n/gold-bucket\n/gold_bucket\n
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 13, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/admin\n/secret\n/hidden\n/flag\n/gold\n/bucket\n/private\n/internal\n/debug\n/backup\n/config\n/gold-bucket\n/gold_bucket\n -> Status: 404, Size: 7990 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1287918674.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/admin\n/secret\n/hidden\n/flag\n/gold\n/bucket\n/private\n/internal\n/debug\n/backup\n/config\n/gold-bucket\n/gold_bucket\n
Status: 404
Size: 7990 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 06:03:48 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7977

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/admin\n/secret\n/hidden\n/flag\n/gold\n/bu...   404      7990      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
