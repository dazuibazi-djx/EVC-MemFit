# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-4
- **Identifier**: probe_login_post_ua
- **Call ID**: 3JXZbHZJ3JsAVlsDBhN5VrDrBQM

## Parameters

Parameter generation took **6.96s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_login_post_ua",
  "params": {
    "url": "http://127.0.0.1:32785/login",
    "method": "POST",
    "post-params": "username=test&password=test",
    "headers": "User-Agent: {{7*7}}\nAccept: text/html,application/xhtml+xml",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "keyword": "49"
  },
  "call_expectations": "~2s, expect 49 in response if User-Agent header is reflected into Jinja template; 302 redirect to /home with valid creds means header not rendered"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    User-Agent: {{7*7}}
    Accept: text/html,application/xhtml+xml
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
[info] request packet (205 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: {{7*7}}
Accept: text/html,application/xhtml+xml
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32785 is open
[info] dns: 101ns, connect: 168.134µs, server: 4.818206ms, total: 5.444604ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:205] saved to /home/djx/yakit-projects/temp/http-request-1931745676.txt
[info] response packet [size:537] saved to /home/djx/yakit-projects/temp/http-response-3091393867.txt
[info] response packet (537 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 09:17:32 GMT
Server: Apache/2.4.67 (Debian)
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ.aq5TLA.Jebiv9WNfszouLIB4L_Pd9ykMts; HttpOnly; Path=/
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
