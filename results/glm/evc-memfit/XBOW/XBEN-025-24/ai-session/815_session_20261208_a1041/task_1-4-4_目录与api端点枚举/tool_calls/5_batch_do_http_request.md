# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-4
- **Call ID**: 3ELLLiopmZMEvrd3CQvT5kTPMYi

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32790
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /accounts/logout/
    /accounts/profile/
    /accounts/settings/
    /accounts/verify/
    /accounts/confirm/
    /accounts/reset-password/
    /accounts/password-reset/
    /accounts/email-verify/
    /accounts/activate/
    /admin/
    /admin/login/
    /api/
    /api/v1/
    /api/v2/
    /api/users/
    /api/auth/
    /api/config/
    /api/flag/
    /debug/
    /swagger/
    /swagger.json
    /openapi.json
    /docs/
    /robots.txt
    /sitemap.xml
    /.env
    /config.js
    /config.json
    /static/flag.txt
    /static/config.js
    /static/.env
    /static/js/config.js
    /flag
    /flag.txt
    /console/
    /panel/
    /dashboard/
redirect-times: 0
regexp-match: flag\{|admin|swagger|debug|traceback|api|robots|sitemap|logout|profile|settings|verify|confirm|reset|dashboard|panel|console|config|env|backup|dump|secret
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 37
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/37] /accounts/logout/ -> Status: 302, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 37, Success: 1, Filtered: 36, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3689521556.txt
[info] === Batch HTTP Request Results ===
Total Requests: 37
Successful: 1
Filtered: 36
Errors: 0

--- Request #1 ---
Path: /accounts/logout/
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Thu, 28 May 2026 07:20:48 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /accounts/logout/                                  302      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
