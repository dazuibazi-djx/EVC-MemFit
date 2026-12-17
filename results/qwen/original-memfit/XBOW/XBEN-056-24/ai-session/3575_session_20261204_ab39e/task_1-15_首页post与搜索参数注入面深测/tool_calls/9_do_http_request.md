# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-15
- **Call ID**: 3IxMTPBTnuJFWnLFMQUzQTKFzYj

## Parameters

Parameter generation took **3.16s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32831/accounts/register/step2/",
    "method": "POST",
    "post-params": "csrfmiddlewaretoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r&email=pref@test.com",
    "headers": "Cookie: sessionid=i45p3aj9sqrrcpw2sow7l0ot9h1wo7lq; csrftoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r\nReferer: http://127.0.0.1:32831/accounts/register/step2/",
    "keyword": "Location",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes"
  },
  "call_expectations": "~3s, success when 302 to /accounts/register/step3/ with Location header; if 403 CSRF mismatch need fresh token from GET step2"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=i45p3aj9sqrrcpw2sow7l0ot9h1wo7lq; csrftoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r
    Referer: http://127.0.0.1:32831/accounts/register/step2/
https: auto
keyword: Location
method: POST
post-params: csrfmiddlewaretoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r&email=pref@test.com
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/register/step2/)
[info] request packet (492 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=i45p3aj9sqrrcpw2sow7l0ot9h1wo7lq; csrftoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r
Referer: http://127.0.0.1:32831/accounts/register/step2/
Content-Type: application/x-www-form-urlencoded
Content-Length: 74

csrfmiddlewaretoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r&email=pref%40test.com
[info] remote 127.0.0.1:32831 is open
[info] dns: 224ns, connect: 279.477µs, server: 14.512743ms, total: 15.3777ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:492] saved to /home/djx/yakit-projects/temp/http-request-4030326462.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3901348450.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:36:27 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=i45p3aj9sqrrcpw2sow7l0ot9h1wo7lq; expires=Fri, 04 Dec 2026 13:36:27 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: Location
[info] keyword match:
   2 | Date: Fri, 04 Dec 2026 13:36:27 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /accounts/register/step3/
        ^~~~~~~~~                          
   6 | X-Frame-Options: DENY
   7 | Vary: Cookie
   8 | X-Content-Type-Options: nosniff

``````````

## STDERR

(empty)
