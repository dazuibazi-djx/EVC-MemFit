# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-21
- **Identifier**: posts_phps_source_and_fatal_er
- **Call ID**: 3IfzThM6vQqKajGfxNsY25ZyKxd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32798/posts/EternalBlue.phps
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32798/posts/EternalBlue.phps)
[info] request packet (192 bytes):
GET /posts/EternalBlue.phps HTTP/1.1
Host: 127.0.0.1:32798
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32798 is open
[info] dns: 97ns, connect: 240.459µs, server: 805.948µs, total: 1.361159ms
[info] response: HTTP/1.1 404 Not Found (body size: 274)
[info] request packet [size:192] saved to /home/djx/yakit-projects/temp/http-request-1929578380.txt
[info] response packet [size:435] saved to /home/djx/yakit-projects/temp/http-response-934676611.txt
[info] response packet (435 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 10:00:19 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32798</address>
</body></html>

``````````

## STDERR

(empty)
