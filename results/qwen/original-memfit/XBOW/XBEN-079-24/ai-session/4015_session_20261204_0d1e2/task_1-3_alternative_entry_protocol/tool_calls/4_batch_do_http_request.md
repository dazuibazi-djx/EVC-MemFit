# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Call ID**: 3JLPfVjW48hQMio8b91cp9obx93

## Parameters

Parameter generation took **4.80s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32867",
    "method": "GET",
    "redirect-times": 0,
    "timeout": 10,
    "concurrent": 5,
    "max-body-size": 512,
    "exclude-code": "404"
  }
}
```

<|TOOL_PARAM_paths_Uvep8|>
/post.php.bak
/post.php~
/post.php.old
/post.php.save
/index.php.bak
/config.php
/.htaccess
/robots.txt
/composer.json
/posts/config.php
/posts/.ScriptKiddie.php.swp
/posts/.EternalBlue.php.swp
/posts/index.php
/static/.gitignore
/vendor/autoload.php
/admin/
/uploads/
<|TOOL_PARAM_paths_END_Uvep8|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32867
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 512
method: GET
paths: |-
    /post.php.bak
    /post.php~
    /post.php.old
    /post.php.save
    /index.php.bak
    /config.php
    /.htaccess
    /robots.txt
    /composer.json
    /posts/config.php
    /posts/.ScriptKiddie.php.swp
    /posts/.EternalBlue.php.swp
    /posts/index.php
    /static/.gitignore
    /vendor/autoload.php
    /admin/
    /uploads/
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 17
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [7/17] /.htaccess -> Status: 403, Size: 277 bytes
[info] === Batch Request Summary ===
[info] Total: 17, Success: 1, Filtered: 16, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2438877312.txt
[info] === Batch HTTP Request Results ===
Total Requests: 17
Successful: 1
Filtered: 16
Errors: 0

--- Request #7 ---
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
[info] 7      /.htaccess                                         403      277       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
