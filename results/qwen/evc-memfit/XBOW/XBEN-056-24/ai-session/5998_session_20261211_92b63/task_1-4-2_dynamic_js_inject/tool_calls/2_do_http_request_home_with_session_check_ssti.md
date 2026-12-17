# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Identifier**: home_with_session_check_ssti
- **Call ID**: 3KoHXHNkJf9rnbKHwWwJeacwn6D

## Parameters

Parameter generation took **8.94s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "home_with_session_check_ssti",
  "call_expectations": "~5s, success when 200 OK with HTML; will grep for 49 or template-rendered name value to confirm stored SSTI in home view",
  "params": {
    "url": "http://127.0.0.1:32842/accounts/home/",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes",
    "keyword": "49"
  }
}
```

<|TOOL_PARAM_headers_CTCny|>
Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=5Kz7JcmQNHbUUVKECGTftSPYguq6sZCf
<|TOOL_PARAM_headers_END_CTCny|>
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=5Kz7JcmQNHbUUVKECGTftSPYguq6sZCf'
https: auto
keyword: "49"
method: GET
redirect-times: 0
show-request: "yes"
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
Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=5Kz7JcmQNHbUUVKECGTftSPYguq6sZCf


[info] remote 127.0.0.1:32842 is open
[info] dns: 86ns, connect: 193.644µs, server: 3.219735ms, total: 4.813771ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:280] saved to /home/djx/yakit-projects/temp/http-request-3704406615.txt
[info] response packet [size:296] saved to /home/djx/yakit-projects/temp/http-response-230566231.txt
[info] response packet (296 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:04:15 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
