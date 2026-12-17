# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: access_api_users_me_via_jwt
- **Call ID**: 3KSkQAu8YJ9KFQoP7cERf3vwszs

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g'
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32786/api/users/me
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32786/api/users/me)
[info] request packet (258 bytes):
GET /api/users/me HTTP/1.1
Host: 127.0.0.1:32786
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g


[info] remote 127.0.0.1:32786 is open
[info] dns: 171ns, connect: 687.745µs, server: 3.926057ms, total: 15.946372ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:258] saved to /home/djx/yakit-projects/temp/http-request-3145402242.txt
[info] response packet [size:452] saved to /home/djx/yakit-projects/temp/http-response-2206985606.txt
[info] response packet (452 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 07 Dec 2026 15:05:37 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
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
