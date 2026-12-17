# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: get_login_slash_404
- **Call ID**: 3KXS4rpCz2kwtOk1h826U36Xbil

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/login/)
[info] request packet (175 bytes):
GET /login/ HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:5003 is open
[info] dns: 176ns, connect: 182.184µs, server: 4.18963ms, total: 15.495103ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-1321128072.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 07 Dec 2026 07:03:51 GMT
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
