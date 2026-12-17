# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-2
- **Identifier**: x_forwarded_for_ssti_home
- **Call ID**: 3JD1nmyaqtgdK0STniTHKDOnO1G

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8
    X-Forwarded-For: {{7*7}}
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32848/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32848/)
[info] request packet (267 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8
X-Forwarded-For: {{7*7}}


[info] remote 127.0.0.1:32848 is open
[info] dns: 152ns, connect: 203.168µs, server: 2.598654ms, total: 3.106285ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:267] saved to /home/djx/yakit-projects/temp/http-request-840934590.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-1883364858.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 02:43:13 GMT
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

``````````

## STDERR

(empty)
