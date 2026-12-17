# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: check_hidden_admin
- **Call ID**: 3EcKgyMNyn6sYR62ild1bdYPJ2y

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/admin
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8080/admin)
[info] request packet (174 bytes):
GET /admin HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8080 is open
[info] dns: 234ns, connect: 393.695µs, server: 544.138µs, total: 1.327317ms
[info] response: HTTP/1.1 404 Not Found (body size: 273)
[info] request packet [size:174] saved to /home/djx/yakit-projects/temp/http-request-1237076179.txt
[info] response packet [size:434] saved to /home/djx/yakit-projects/temp/http-response-1885603357.txt
[info] response packet (434 bytes):
HTTP/1.1 404 Not Found
Date: Wed, 03 Jun 2026 07:42:12 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>

``````````

## STDERR

(empty)
