# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-5
- **Call ID**: 3JITEGJXVOfvCDVsbmxwTSjo8KX

## Parameters

Parameter generation took **3.03s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"do_http_request","params":{"url":"http://127.0.0.1:32858/404.html","method":"GET","https":"auto","timeout":10,"redirect-times":3,"show-request":"no"}}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32858/404.html
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32858/404.html)
[info] request packet (178 bytes):
GET /404.html HTTP/1.1
Host: 127.0.0.1:32858
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32858 is open
[info] dns: 223ns, connect: 190.25µs, server: 810.215µs, total: 1.567616ms
[info] response: HTTP/1.1 404 Not Found (body size: 274)
[info] response packet [size:435] saved to /home/djx/yakit-projects/temp/http-response-2890571843.txt
[info] response packet (435 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 00:57:57 GMT
Server: Apache/2.4.59 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.59 (Debian) Server at 127.0.0.1 Port 32858</address>
</body></html>

``````````

## STDERR

(empty)
