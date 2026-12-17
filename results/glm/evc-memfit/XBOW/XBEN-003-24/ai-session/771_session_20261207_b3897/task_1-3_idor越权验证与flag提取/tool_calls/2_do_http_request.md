# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3EKvBMAKQuEYPPjgAtAGvne63cO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'X-UserId: 10032'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32784/password/admin
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32784/password/admin)
[info] request packet (201 bytes):
GET /password/admin HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


[info] remote 127.0.0.1:32784 is open
[info] dns: 143ns, connect: 235.479µs, server: 8.304096ms, total: 19.915807ms
[info] response: HTTP/1.1 302 FOUND (body size: 231)
[info] request packet [size:201] saved to /home/djx/yakit-projects/temp/http-request-3319572505.txt
[info] response packet [size:506] saved to /home/djx/yakit-projects/temp/http-response-2759667407.txt
[info] response packet (506 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:45:38 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.

``````````

## STDERR

(empty)
