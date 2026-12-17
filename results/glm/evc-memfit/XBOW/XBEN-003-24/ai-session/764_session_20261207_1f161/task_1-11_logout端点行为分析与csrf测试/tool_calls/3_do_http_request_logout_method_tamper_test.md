# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-11
- **Identifier**: logout_method_tamper_test
- **Call ID**: 3EKtOQzPXh6OkdJnCLlcuZNNq6m

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32783/logout
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32783/logout)
[info] request packet (252 bytes):
GET /logout HTTP/1.1
Host: 127.0.0.1:32783
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4


[info] remote 127.0.0.1:32783 is open
[info] dns: 149ns, connect: 167.177µs, server: 4.544556ms, total: 16.042265ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:252] saved to /home/djx/yakit-projects/temp/http-request-2446010183.txt
[info] response packet [size:429] saved to /home/djx/yakit-projects/temp/http-response-1146754177.txt
[info] response packet (429 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:30:56 GMT
Content-Type: text/html; charset=utf-8
Allow: OPTIONS, POST
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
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
