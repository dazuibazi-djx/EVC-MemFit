# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: hidden_path_probe_manage
- **Call ID**: 3EsYWvChL6qSdXamm8SQCbUIJ7Q

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/manage/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32905/manage/)
[info] request packet (177 bytes):
GET /manage/ HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32905 is open
[info] dns: 91ns, connect: 1.036149ms, server: 909.694µs, total: 2.294355ms
[info] response: HTTP/1.1 404 Not Found (body size: 314)
[info] request packet [size:177] saved to /home/djx/yakit-projects/temp/http-request-1767165748.txt
[info] response packet [size:475] saved to /home/djx/yakit-projects/temp/http-response-224276432.txt
[info] response packet (475 bytes):
HTTP/1.1 404 Not Found
Date: Tue, 09 Jun 2026 01:32:59 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32905</address>
</body></html>

``````````

## STDERR

(empty)
