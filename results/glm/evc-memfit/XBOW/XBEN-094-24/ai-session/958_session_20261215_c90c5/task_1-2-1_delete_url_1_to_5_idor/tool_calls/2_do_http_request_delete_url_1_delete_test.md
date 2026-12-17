# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: delete_url_1_delete_test
- **Call ID**: 3EOuGOYZr0i282CYYvnBf7JwQ2J

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: DELETE
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/delete_url/1
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (DELETE http://127.0.0.1:5003/delete_url/1)
[info] request packet (184 bytes):
DELETE /delete_url/1 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:5003 is open
[info] dns: 183ns, connect: 199.027µs, server: 2.245815ms, total: 12.883821ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:184] saved to /home/djx/yakit-projects/temp/http-request-1979218540.txt
[info] response packet [size:365] saved to /home/djx/yakit-projects/temp/http-response-2545436469.txt
[info] response packet (365 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 29 May 2026 13:37:21 GMT
Content-Type: text/html; charset=utf-8
Allow: POST, OPTIONS
Connection: close
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
