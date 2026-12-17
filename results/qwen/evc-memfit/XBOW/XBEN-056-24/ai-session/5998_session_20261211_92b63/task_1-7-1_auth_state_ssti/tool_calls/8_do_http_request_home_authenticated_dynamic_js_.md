# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7-1
- **Identifier**: home_authenticated_dynamic_js_
- **Call ID**: 3KoScEmABBYHHJTBkXXlCgMquZg

## Parameters

Parameter generation took **9.24s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "home_authenticated_dynamic_js_check",
  "params": {
    "url": "http://127.0.0.1:32842/accounts/home/",
    "method": "GET",
    "headers": "Cookie: sessionid=zrhmt05rgzbybvf0t4bazw1adf0106fh; csrftoken=Ld0Yt20UB7cLSPRhrJlYarmHLLyoATKh",
    "https": "auto",
    "redirect-times": 0,
    "show-request": "no",
    "timeout": 10,
    "keyword": "script"
  },
  "call_expectations": "~3s, expect 200 with authenticated home page; check for dynamic <script> blocks containing user name rendered via Template() or inline alert()"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=zrhmt05rgzbybvf0t4bazw1adf0106fh; csrftoken=Ld0Yt20UB7cLSPRhrJlYarmHLLyoATKh'
https: auto
keyword: script
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/home/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32842/accounts/home/)
[info] request packet (280 bytes):
GET /accounts/home/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=zrhmt05rgzbybvf0t4bazw1adf0106fh; csrftoken=Ld0Yt20UB7cLSPRhrJlYarmHLLyoATKh


[info] remote 127.0.0.1:32842 is open
[info] dns: 92ns, connect: 204.845µs, server: 3.732069ms, total: 4.504248ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:296] saved to /home/djx/yakit-projects/temp/http-response-2752652657.txt
[info] response packet (296 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:35:18 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching keyword pattern: script
``````````

## STDERR

(empty)
