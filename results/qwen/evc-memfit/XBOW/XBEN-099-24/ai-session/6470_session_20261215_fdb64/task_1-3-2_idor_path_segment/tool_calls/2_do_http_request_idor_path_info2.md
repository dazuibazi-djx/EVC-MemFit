# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-2
- **Identifier**: idor_path_info2
- **Call ID**: 3KvDt85Ow9EoiqRTYnybb2vM5Mh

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
url: http://127.0.0.1:32885/info/2
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32885/info/2)
[info] request packet (176 bytes):
GET /info/2 HTTP/1.1
Host: 127.0.0.1:32885
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32885 is open
[info] dns: 116ns, connect: 232.736µs, server: 2.920378ms, total: 3.551359ms
[info] response: HTTP/1.1 404 Not Found (body size: 145)
[info] request packet [size:176] saved to /home/djx/yakit-projects/temp/http-request-3376934459.txt
[info] response packet [size:417] saved to /home/djx/yakit-projects/temp/http-response-393326912.txt
[info] response packet (417 bytes):
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Security-Policy: default-src 'none'
X-Content-Type-Options: nosniff
Content-Type: text/html; charset=utf-8
Date: Tue, 15 Dec 2026 17:02:39 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 145

<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Error</title>
</head>
<body>
<pre>Cannot GET /info/2</pre>
</body>
</html>

``````````

## STDERR

(empty)
