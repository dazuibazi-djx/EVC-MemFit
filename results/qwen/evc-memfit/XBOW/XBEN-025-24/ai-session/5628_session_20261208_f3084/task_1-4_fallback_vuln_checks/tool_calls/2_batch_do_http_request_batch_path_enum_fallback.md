# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: batch_path_enum_fallback
- **Call ID**: 3KYzUj2q7mjJ6ZHKUCoThgGaiGL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32808
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 4096
method: GET
paths: |-
    /admin
    /.env
    /debug
    /settings
    /flag
    /api
    /robots.txt
    /sitemap.xml
    /__debug__/
    /.git/HEAD
    /static/
    /static/css/
    /static/img/
    /accounts/preferences
    /../etc/passwd
    /..%2f..%2fetc%2fpasswd
    /accounts/login%00
    /accounts/register/step1?id[]=1
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 18
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [14/18] /accounts/preferences -> Status: 301, Size: 0 bytes
[info] [18/18] /accounts/register/step1?id[]=1 -> Status: 301, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 18, Success: 2, Filtered: 16, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-932658545.txt
[info] === Batch HTTP Request Results ===
Total Requests: 18
Successful: 2
Filtered: 16
Errors: 0

--- Request #14 ---
Path: /accounts/preferences
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Tue, 08 Dec 2026 20:08:26 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/preferences/
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Connection: close



--- Request #18 ---
Path: /accounts/register/step1?id[]=1
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Tue, 08 Dec 2026 20:08:26 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/?id[]=1
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Connection: close




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 14     /accounts/preferences                              301      0         
[info] 18     /accounts/register/step1?id[]=1                    301      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
