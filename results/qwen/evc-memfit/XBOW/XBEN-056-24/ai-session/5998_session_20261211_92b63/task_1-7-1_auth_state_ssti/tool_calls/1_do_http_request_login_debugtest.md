# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7-1
- **Identifier**: login_debugtest
- **Call ID**: 3KoS22mp0moVCXPZipUrqo3sq7Z

## Parameters

Parameter generation took **14.24s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "login_debugtest",
  "params": {
    "url": "http://127.0.0.1:32842/accounts/login",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~3s, expect 200 with login form containing csrfmiddlewaretoken; will use token to POST login with debugtest@example.com in next step"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32842/accounts/login)
[info] request packet (184 bytes):
GET /accounts/login HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32842 is open
[info] dns: 292ns, connect: 201.466µs, server: 14.586276ms, total: 15.661548ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] response packet [size:300] saved to /home/djx/yakit-projects/temp/http-response-351361675.txt
[info] response packet (300 bytes):
HTTP/1.1 301 Moved Permanently
Date: Fri, 11 Dec 2026 07:30:34 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/login/
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Connection: close


``````````

## STDERR

(empty)
