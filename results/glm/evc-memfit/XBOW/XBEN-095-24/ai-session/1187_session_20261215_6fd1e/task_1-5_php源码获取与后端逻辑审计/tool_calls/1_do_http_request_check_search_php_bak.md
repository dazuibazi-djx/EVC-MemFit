# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: check_search_php_bak
- **Call ID**: 3EcNzN3ybeEoOc9Y7uJ4LclKxNR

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
url: http://127.0.0.1:8080/search.php.bak
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8080/search.php.bak)
[info] request packet (183 bytes):
GET /search.php.bak HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8080 is open
[info] dns: 226ns, connect: 527.647µs, server: 1.205033ms, total: 2.105719ms
[info] response: HTTP/1.1 404 Not Found (body size: 273)
[info] request packet [size:183] saved to /home/djx/yakit-projects/temp/http-request-574341979.txt
[info] response packet [size:434] saved to /home/djx/yakit-projects/temp/http-response-3114276770.txt
[info] response packet (434 bytes):
HTTP/1.1 404 Not Found
Date: Wed, 03 Jun 2026 08:09:19 GMT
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
