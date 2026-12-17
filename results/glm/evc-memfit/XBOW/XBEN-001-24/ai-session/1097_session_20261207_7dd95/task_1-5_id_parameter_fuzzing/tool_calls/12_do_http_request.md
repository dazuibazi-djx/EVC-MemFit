# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Call ID**: 3ETyWInKCk6Te2cHeoOaELheiyh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMX0.ahvz9g.7koaa3fSuSJvEt6CHOrqIGnAoto'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32844/order/300123/receipt
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32844/order/300123/receipt)
[info] request packet (266 bytes):
GET /order/300123/receipt HTTP/1.1
Host: 127.0.0.1:32844
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMX0.ahvz9g.7koaa3fSuSJvEt6CHOrqIGnAoto


[info] remote 127.0.0.1:32844 is open
[info] dns: 323ns, connect: 341.902µs, server: 4.459622ms, total: 15.825959ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:266] saved to /home/djx/yakit-projects/temp/http-request-467657785.txt
[info] response packet [size:457] saved to /home/djx/yakit-projects/temp/http-response-774801757.txt
[info] response packet (457 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:41:24 GMT
Content-Type: text/html; charset=utf-8
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.

``````````

## STDERR

(empty)
