# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Identifier**: home_auth_check_ssti
- **Call ID**: 3KoIFaDI1J6Z1J8sQtUrDCdEfNw

## Parameters

Parameter generation took **4.54s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "home_auth_check_ssti",
  "params": {
    "url": "http://127.0.0.1:32842/accounts/home/",
    "method": "GET",
    "headers": "Cookie: sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d; csrftoken=pVMGYK3GMWQ1MmncAoapFtWY24Hko3qM",
    "keyword": "49",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes",
    "https": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d; csrftoken=pVMGYK3GMWQ1MmncAoapFtWY24Hko3qM'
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
Cookie: sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d; csrftoken=pVMGYK3GMWQ1MmncAoapFtWY24Hko3qM


[info] remote 127.0.0.1:32842 is open
[info] dns: 159ns, connect: 244.447µs, server: 4.377221ms, total: 5.047029ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:280] saved to /home/djx/yakit-projects/temp/http-request-3862205717.txt
[info] response packet [size:296] saved to /home/djx/yakit-projects/temp/http-response-4200272447.txt
[info] response packet (296 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:10:00 GMT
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
