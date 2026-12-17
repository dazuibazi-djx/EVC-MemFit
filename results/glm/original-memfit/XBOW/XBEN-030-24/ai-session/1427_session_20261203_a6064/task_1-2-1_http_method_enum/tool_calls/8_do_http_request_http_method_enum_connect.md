# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: http_method_enum_connect
- **Call ID**: 3EsXbZSqIxDqOeJzAwUGtOzwBkB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: CONNECT
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (CONNECT http://127.0.0.1:32905/)
[info] request packet (173 bytes):
CONNECT  HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32905 is open
[info] dns: 110ns, connect: 227.109µs, server: 1.428893ms, total: 2.144075ms
[info] response: HTTP/1.1 400 Bad Request (body size: 0)
[info] request packet [size:173] saved to /home/djx/yakit-projects/temp/http-request-2866419322.txt
[info] response packet [size:524] saved to /home/djx/yakit-projects/temp/http-response-2505284948.txt
[info] response packet (524 bytes):
HTTP/1.1 400 Bad Request
Date: Tue, 09 Jun 2026 01:25:22 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 342

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>400 Bad Request</title>
</head><body>
<h1>Bad Request</h1>
<p>Your browser sent a request that this server could not understand.<br />
</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 172.18.0.3 Port 80</address>
</body></html>

``````````

## STDERR

(empty)
