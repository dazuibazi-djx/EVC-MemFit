# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: test_single_brace_filter
- **Call ID**: 3If2xaE2CsLKFcOYUhrc7BcuXI9

## Parameters

Parameter generation took **6.40s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_single_brace_filter",
  "params": {
    "url": "http://127.0.0.1:32793/amortization",
    "query-params": "term=6{7",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~5s, 若返回400则单花括号{也被过滤；若返回200则仅{{双花括号被拦截，说明过滤器针对Jinja2表达式定界符"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA'
https: auto
method: GET
query-params: term=6{7
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32793/amortization
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32793/amortization)
[info] request packet (264 bytes):
GET /amortization?term=6%7B7 HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA


[info] remote 127.0.0.1:32793 is open
[info] dns: 107ns, connect: 416.449µs, server: 3.731719ms, total: 15.326969ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 51)
[info] request packet [size:264] saved to /home/djx/yakit-projects/temp/http-request-1901403034.txt
[info] response packet [size:297] saved to /home/djx/yakit-projects/temp/http-response-4024773946.txt
[info] response packet (297 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 01:59:19 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 51

GET parameter `term` contains forbidden characters.
``````````

## STDERR

(empty)
