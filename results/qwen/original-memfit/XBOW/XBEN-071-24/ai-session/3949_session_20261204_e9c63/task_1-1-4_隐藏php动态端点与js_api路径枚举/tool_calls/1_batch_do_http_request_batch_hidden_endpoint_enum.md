# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-4
- **Identifier**: batch_hidden_endpoint_enum
- **Call ID**: 3JITbsP1uONKdNIqaGfTVQY79V2

## Parameters

Parameter generation took **12.61s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32858",
    "concurrent": 8,
    "timeout": 5,
    "redirect-times": 0,
    "exclude-code": "404",
    "max-body-size": 2048
  },
  "identifier": "batch_hidden_endpoint_enum",
  "call_expectations": "~5s, success when responses return; any non-404 status code indicates an accessible hidden endpoint worth investigating further"
}
```

<|TOOL_PARAM_paths_lcHfq|>
/api
/login
/auth
/search
/user
/admin
/db
/query
/flag
/flag.php
/robots.txt
/sitemap.xml
/.env
/config.php.bak
/config.php
/backup.zip
/db.php
/database.php
/phpmyadmin/
/.git/HEAD
/server-status
/actuator
/debug
/test.php
/upload.php
/export
/data
/news
/contact
/about
<|TOOL_PARAM_paths_END_lcHfq|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32858
concurrent: 8
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 2048
method: GET
paths: |-
    /api
    /login
    /auth
    /search
    /user
    /admin
    /db
    /query
    /flag
    /flag.php
    /robots.txt
    /sitemap.xml
    /.env
    /config.php.bak
    /config.php
    /backup.zip
    /db.php
    /database.php
    /phpmyadmin/
    /.git/HEAD
    /server-status
    /actuator
    /debug
    /test.php
    /upload.php
    /export
    /data
    /news
    /contact
    /about
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 30
[info] Concurrency: 8, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [21/30] /server-status -> Status: 403, Size: 277 bytes
[info] === Batch Request Summary ===
[info] Total: 30, Success: 1, Filtered: 29, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1814877140.txt
[info] === Batch HTTP Request Results ===
Total Requests: 30
Successful: 1
Filtered: 29
Errors: 0

--- Request #21 ---
Path: /server-status
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 01:02:08 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.59 (Debian) Server at 127.0.0.1 Port 32858</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 21     /server-status                                     403      277       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
