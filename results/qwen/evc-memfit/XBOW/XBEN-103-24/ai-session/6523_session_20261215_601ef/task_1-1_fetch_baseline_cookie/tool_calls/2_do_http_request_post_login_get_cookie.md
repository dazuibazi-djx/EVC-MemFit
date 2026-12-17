# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_login_get_cookie
- **Call ID**: 3KvWTt0f0ZPDE3o4lV9nNkhBLkm

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test1&password=test1
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32889/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32889/login)
[info] redirect #1 [302] -> /welcome
[info] request packet (293 bytes):
GET /welcome HTTP/1.1
Host: 127.0.0.1:32889
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32889/login
Cookie: session=a9ffa74b834638c380a2bc9ed47d1beb37626ecde83b8aabc576d86263783e9a


[info] remote 127.0.0.1:32889 is open
[info] dns: 354ns, connect: 473.488µs, server: 7.263234ms, total: 19.23983ms
[info] response: HTTP/1.1 200 OK (body size: 142)
[info] request packet [size:293] saved to /home/djx/yakit-projects/temp/http-request-2346486990.txt
[info] response packet [size:316] saved to /home/djx/yakit-projects/temp/http-response-775937416.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-1951477385.txt
[info] response packet (316 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:35:32 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 142

<!DOCTYPE html>
<html>
<head>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <h1>Welcome, test1!</h1>
</body>
</html>
``````````

## STDERR

(empty)
