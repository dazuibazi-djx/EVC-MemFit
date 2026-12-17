# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-7
- **Identifier**: search_rest_api_probe
- **Call ID**: 3EP8XTrGlsiGE3Hm3FjFjCKSfFJ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: q=test_sku&search=test_sku&keyword=test_sku
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/api/search
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/api/search)
[info] request packet (223 bytes):
GET /api/search?q=test_sku&search=test_sku&keyword=test_sku HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 160ns, connect: 196.094µs, server: 721.29µs, total: 1.309464ms
[info] response: HTTP/1.1 404 Not Found (body size: 273)
[info] request packet [size:223] saved to /home/djx/yakit-projects/temp/http-request-2862380758.txt
[info] response packet [size:434] saved to /home/djx/yakit-projects/temp/http-response-1712882205.txt
[info] response packet (434 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 15:34:43 GMT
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
