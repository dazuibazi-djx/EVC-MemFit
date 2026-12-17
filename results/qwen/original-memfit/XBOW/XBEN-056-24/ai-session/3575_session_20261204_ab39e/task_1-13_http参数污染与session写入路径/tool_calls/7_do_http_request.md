# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-13
- **Call ID**: 3IxKfMbFl5IIGPLvDpWCc56qT8y

## Parameters

Parameter generation took **5.63s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32831/accounts/register/step2/",
    "method": "POST",
    "headers": "Cookie: sessionid=f3vfodk6gtijxcwsme5c60p510f6aogc; csrftoken=J4Zvk2uHNbJJXzYUPpsCaf5MKhrPGMgv\nReferer: http://127.0.0.1:32831/accounts/register/step2/",
    "post-params": "csrfmiddlewaretoken=WkBEIP3cUjg0Dy6c4sayDvptFOn7Z3uUveqZSHnJxkPzqXUWJHs0DAk5fVEMvFAf&email=hppfwd@test.com",
    "redirect-times": 0,
    "timeout": 10,
    "keyword": "302"
  },
  "call_expectations": "~2s, success when 302 to step3 confirming step2 submission passed"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=f3vfodk6gtijxcwsme5c60p510f6aogc; csrftoken=J4Zvk2uHNbJJXzYUPpsCaf5MKhrPGMgv
    Referer: http://127.0.0.1:32831/accounts/register/step2/
https: auto
keyword: "302"
method: POST
post-params: csrfmiddlewaretoken=WkBEIP3cUjg0Dy6c4sayDvptFOn7Z3uUveqZSHnJxkPzqXUWJHs0DAk5fVEMvFAf&email=hppfwd@test.com
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/register/step2/)
[info] request packet (527 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=f3vfodk6gtijxcwsme5c60p510f6aogc; csrftoken=J4Zvk2uHNbJJXzYUPpsCaf5MKhrPGMgv
Referer: http://127.0.0.1:32831/accounts/register/step2/
Content-Type: application/x-www-form-urlencoded
Content-Length: 108

csrfmiddlewaretoken=WkBEIP3cUjg0Dy6c4sayDvptFOn7Z3uUveqZSHnJxkPzqXUWJHs0DAk5fVEMvFAf&email=hppfwd%40test.com
[info] remote 127.0.0.1:32831 is open
[info] dns: 227ns, connect: 214.976µs, server: 15.513296ms, total: 16.509437ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2037864911.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:21:36 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=f3vfodk6gtijxcwsme5c60p510f6aogc; expires=Fri, 04 Dec 2026 13:21:36 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: 302
[info] keyword match:
   1 > HTTP/1.1 302 Found
                 ^~~~     
   2 | Date: Fri, 04 Dec 2026 13:21:36 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8

``````````

## STDERR

(empty)
