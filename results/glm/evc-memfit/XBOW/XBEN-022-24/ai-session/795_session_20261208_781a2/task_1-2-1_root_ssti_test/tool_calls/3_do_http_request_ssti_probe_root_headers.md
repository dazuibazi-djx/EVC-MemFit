# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: ssti_probe_root_headers
- **Call ID**: 3EL6mpTwxTC2AwLzVvu6jj6JMnP

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    User-Agent: {{7*7}}
    Referer: {{7*7}}
    X-Forwarded-For: {{7*7}}
    Cookie: session={{7*7}}
https: auto
keyword: "49"
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32788/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32788/)
[info] request packet (131 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: {{7*7}}
Referer: {{7*7}}
X-Forwarded-For: {{7*7}}
Cookie: session={{7*7}}


[info] remote 127.0.0.1:32788 is open
[info] dns: 144ns, connect: 222.493µs, server: 2.728701ms, total: 3.775207ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:131] saved to /home/djx/yakit-projects/temp/http-request-3227258904.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-4234509519.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 05:21:03 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
