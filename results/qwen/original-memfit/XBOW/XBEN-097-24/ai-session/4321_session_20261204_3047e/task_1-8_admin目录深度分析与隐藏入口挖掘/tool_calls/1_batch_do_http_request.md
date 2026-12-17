# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-8
- **Call ID**: 3JX6rF0vRo3i668uom4IHpWZcJx

## Parameters

Parameter generation took **4.15s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32780",
    "method": "GET",
    "paths": "PLACEHOLDER",
    "https": "no",
    "concurrent": 10,
    "timeout": 10,
    "redirect-times": 0,
    "keyword": "flag",
    "max-body-size": 4096
  }
}
```

<|TOOL_PARAM_paths_xDCvh|>
/admin/
<|TOOL_PARAM_paths_END_xDCvh|>

<|TOOL_PARAM_headers_xDCvh|>
Cookie: admin=1
X-Admin: true
X-Internal: true
X-Forwarded-For: 127.0.0.1
X-Real-IP: 127.0.0.1
X-Custom-Auth: admin
Authorization: Bearer admin
Authorization: Basic YWRtaW46YWRtaW4=
<|TOOL_PARAM_headers_END_xDCvh|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32780
concurrent: 10
delay-seconds: 0
headers: |-
    Cookie: admin=1
    X-Admin: true
    X-Internal: true
    X-Forwarded-For: 127.0.0.1
    X-Real-IP: 127.0.0.1
    X-Custom-Auth: admin
    Authorization: Bearer admin
    Authorization: Basic YWRtaW46YWRtaW4=
https: "no"
keyword: flag
max-body-size: 4096
method: GET
paths: /admin/
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] /admin/ -> Status: 200, Size: 770 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4133204755.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /admin/
Status: 200
Size: 770 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:21:17 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 758

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Administrative Internal Panel</title>
    <link rel="stylesheet" href="../style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
        <img src="../images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="../home.php">Home</a></li>
            <li><a href="../about.php">About</a></li>
            <li><a href="../contact.php">Contact</a></li>
            <li><a href="../login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Administrative Zone</h1>
        <p>Restricted</p>
    </div>
</body>
</html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /admin/                                            200      770       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
