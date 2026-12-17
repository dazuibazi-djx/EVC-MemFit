# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: post_login_trailing_slash_test
- **Call ID**: 3JXXm8gB2tYB7f1vfizkI5YmPSr

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: username=test1&password=test1
headers: 'Content-Type: application/x-www-form-urlencoded'
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32784/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32784/login/)
[info] request packet (275 bytes):
POST /login/ HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

username=test1&password=test1
[info] remote 127.0.0.1:32784 is open
[info] dns: 170ns, connect: 225.803µs, server: 3.77506ms, total: 14.933877ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:275] saved to /home/djx/yakit-projects/temp/http-request-389007321.txt
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-2484954969.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 09:02:23 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
