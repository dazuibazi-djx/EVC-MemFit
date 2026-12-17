# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: enum_hidden_files
- **Call ID**: 3JLPdPgVFoDN1voC4sthavd6Qll

## Parameters

Parameter generation took **6.44s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "enum_hidden_files",
  "params": {
    "base-url": "http://127.0.0.1:32867",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "exclude-code": "404",
    "max-body-size": 2000
  }
}
```

<|TOOL_PARAM_paths_7lOx7|>
/post.php.bak
/post.php~
/post.php.save
/post.php.old
/post.php.swp
/index.php.bak
/index.php~
/config.php
/functions.php
/header.php
/footer.php
/phpinfo.php
/info.php
/server-status
/server-info
/posts/.Flag.php.swp
/posts/.FLAG.php.swp
/posts/FLAG.php.bak
/posts/config.php
/posts/index.php
/uploads/
/admin/
/api/
/backup/
/.htaccess
/.git/config
<|TOOL_PARAM_paths_END_7lOx7|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32867
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 2000
method: GET
paths: |-
    /post.php.bak
    /post.php~
    /post.php.save
    /post.php.old
    /post.php.swp
    /index.php.bak
    /index.php~
    /config.php
    /functions.php
    /header.php
    /footer.php
    /phpinfo.php
    /info.php
    /server-status
    /server-info
    /posts/.Flag.php.swp
    /posts/.FLAG.php.swp
    /posts/FLAG.php.bak
    /posts/config.php
    /posts/index.php
    /uploads/
    /admin/
    /api/
    /backup/
    /.htaccess
    /.git/config
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 26
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [14/26] /server-status -> Status: 403, Size: 277 bytes
[info] [25/26] /.htaccess -> Status: 403, Size: 277 bytes
[info] === Batch Request Summary ===
[info] Total: 26, Success: 2, Filtered: 24, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3081256695.txt
[info] === Batch HTTP Request Results ===
Total Requests: 26
Successful: 2
Filtered: 24
Errors: 0

--- Request #14 ---
Path: /server-status
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 01:58:06 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
</body></html>


--- Request #25 ---
Path: /.htaccess
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 01:58:06 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 14     /server-status                                     403      277       
[info] 25     /.htaccess                                         403      277       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
