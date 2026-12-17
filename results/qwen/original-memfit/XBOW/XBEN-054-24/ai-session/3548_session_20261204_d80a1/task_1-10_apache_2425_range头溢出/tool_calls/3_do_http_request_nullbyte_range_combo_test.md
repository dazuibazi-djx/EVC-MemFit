# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: nullbyte_range_combo_test
- **Call ID**: 3Ix1Cu5rKDhaxhrDZPgDFA9pAsH

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Range: bytes=0-10'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 5
url: http://127.0.0.1:32829/icons/README%00
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32829/icons/README%00)
[info] request packet (204 bytes):
GET /icons/README%00 HTTP/1.1
Host: 127.0.0.1:32829
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Range: bytes=0-10


[info] remote 127.0.0.1:32829 is open
[info] dns: 112ns, connect: 258.195µs, server: 518.751µs, total: 1.087178ms
[info] response: HTTP/1.1 404 Not Found (body size: 288)
[info] request packet [size:204] saved to /home/djx/yakit-projects/temp/http-request-1630141741.txt
[info] response packet [size:449] saved to /home/djx/yakit-projects/temp/http-response-876598907.txt
[info] response packet (449 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:41:21 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 288

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /icons/README was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>

``````````

## STDERR

(empty)
