# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-7
- **Identifier**: test_git_config_exposed
- **Call ID**: 3EykM4nK3JQEfpHuWU9QufAuNAc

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
url: http://127.0.0.1:8081/.git/config
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/.git/config)
[info] request packet (180 bytes):
GET /.git/config HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 137ns, connect: 456.2µs, server: 1.154978ms, total: 2.154215ms
[info] response: HTTP/1.1 404 Not Found (body size: 273)
[info] request packet [size:180] saved to /home/djx/yakit-projects/temp/http-request-4271050636.txt
[info] response packet [size:434] saved to /home/djx/yakit-projects/temp/http-response-2984338276.txt
[info] response packet (434 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 11 Jun 2026 06:09:05 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>

``````````

## STDERR

(empty)
