# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: control_negative_test_etc_pass
- **Call ID**: 3IfOtQzIhayAqOmtxRKZB5514Pc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: "no"
keyword: root:x:0:0
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32796/etc/passwd
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32796/etc/passwd)
[info] request packet (180 bytes):
GET /etc/passwd HTTP/1.1
Host: 127.0.0.1:32796
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32796 is open
[info] dns: 389ns, connect: 324.442µs, server: 1.311345ms, total: 2.030894ms
[info] response: HTTP/1.1 404 Not Found (body size: 196)
[info] request packet [size:180] saved to /home/djx/yakit-projects/temp/http-request-3658444314.txt
[info] response packet [size:355] saved to /home/djx/yakit-projects/temp/http-response-3638547494.txt
[info] response packet (355 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 04:59:30 GMT
Server: Apache/2.4.50 (Unix)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 196

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
</body></html>

[info] searching keyword pattern: root:x:0:0
``````````

## STDERR

(empty)
