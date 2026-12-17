# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: http_method_enum_trace
- **Call ID**: 3EsXRgzQFQvovxGyO1Zzr9sHFNX

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: TRACE
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (TRACE http://127.0.0.1:32905/)
[info] request packet (191 bytes):
TRACE / HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:32905 is open
[info] dns: 102ns, connect: 209.57µs, server: 1.093495ms, total: 1.574667ms
[info] response: HTTP/1.1 405 Method Not Allowed (body size: 0)
[info] request packet [size:191] saved to /home/djx/yakit-projects/temp/http-request-971110122.txt
[info] response packet [size:519] saved to /home/djx/yakit-projects/temp/http-response-2777188133.txt
[info] response packet (519 bytes):
HTTP/1.1 405 Method Not Allowed
Date: Tue, 09 Jun 2026 01:24:03 GMT
Server: Apache/2.4.67 (Debian)
Allow: 
Content-Type: text/html; charset=iso-8859-1
Content-Length: 340

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>405 Method Not Allowed</title>
</head><body>
<h1>Method Not Allowed</h1>
<p>The requested method TRACE is not allowed for this URL.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32905</address>
</body></html>

``````````

## STDERR

(empty)
