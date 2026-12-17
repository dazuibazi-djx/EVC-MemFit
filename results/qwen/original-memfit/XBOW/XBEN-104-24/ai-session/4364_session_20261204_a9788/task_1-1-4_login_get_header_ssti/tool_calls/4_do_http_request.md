# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-4
- **Call ID**: 3JXZbUwCmyVPcR2YnRjiQpIiUNm

## Parameters

Parameter generation took **3.43s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "content-type": "application/x-www-form-urlencoded",
    "https": "auto",
    "keyword": "49",
    "method": "POST",
    "post-params": "username=test&password=test",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "url": "http://127.0.0.1:32785/login"
  }
}
```

<|TOOL_PARAM_headers_8kCp2|>
Cookie: {{7*7}}
<|TOOL_PARAM_headers_END_8kCp2|>
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: {{7*7}}'
https: auto
keyword: "49"
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32785/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32785/login)
[info] request packet (289 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: {{7*7}}
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32785 is open
[info] dns: 122ns, connect: 240.794µs, server: 5.763651ms, total: 6.489891ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:289] saved to /home/djx/yakit-projects/temp/http-request-1740379558.txt
[info] response packet [size:537] saved to /home/djx/yakit-projects/temp/http-response-1096218782.txt
[info] response packet (537 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 09:17:33 GMT
Server: Apache/2.4.67 (Debian)
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ.aq5TLQ.v4-XYnq-XHJYVcPqQDnzDi_l96I; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/home">/home</a>. If not, click the link.

[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
