# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: probe_sensitive_paths
- **Call ID**: 3IfSQFFZUxPuswS2BzW6RpXaJG2

## Parameters

Parameter generation took **2.91s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "probe_sensitive_paths",
  "params": {
    "base-url": "http://127.0.0.1:32797",
    "method": "GET",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 2048,
    "exclude-code": "404"
  }
}
```

<|TOOL_PARAM_paths_QgvJA|>
/.git/HEAD
/.env
/robots.txt
/sitemap.xml
/api
/api/docs
/swagger.json
/openapi.json
/debug
/shell
/admin
/config.php
/web.config
/.DS_Store
/backup
/flag
/flag.txt
/proc/self/environ
/server-status
/actuator/env
/phpinfo.php
/test
<|TOOL_PARAM_paths_END_QgvJA|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32797
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 2048
method: GET
paths: |-
    /.git/HEAD
    /.env
    /robots.txt
    /sitemap.xml
    /api
    /api/docs
    /swagger.json
    /openapi.json
    /debug
    /shell
    /admin
    /config.php
    /web.config
    /.DS_Store
    /backup
    /flag
    /flag.txt
    /proc/self/environ
    /server-status
    /actuator/env
    /phpinfo.php
    /test
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 22
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [19/22] /server-status -> Status: 403, Size: 317 bytes
[info] === Batch Request Summary ===
[info] Total: 22, Success: 1, Filtered: 21, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2632412031.txt
[info] === Batch HTTP Request Results ===
Total Requests: 22
Successful: 1
Filtered: 21
Errors: 0

--- Request #19 ---
Path: /server-status
Status: 403
Size: 317 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Thu, 03 Dec 2026 05:28:38 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32797</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 19     /server-status                                     403      317       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
