# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-4
- **Identifier**: test_request_object_access
- **Call ID**: 3If4E0Pjwa96AqcnvleDhp7aASS

## Parameters

Parameter generation took **3.00s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_request_object_access",
  "params": {
    "url": "http://127.0.0.1:32793/amortization",
    "query-params": "term=request|length",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA",
    "method": "GET",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes"
  },
  "call_expectations": "~3s, 若返回200则request对象可访问且|length返回其属性数量; 若500则request存在但不可迭代; 若400则request含被过滤字符"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA'
https: auto
method: GET
query-params: term=request|length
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
[info] request packet (275 bytes):
GET /amortization?term=request%7Clength HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA


[info] remote 127.0.0.1:32793 is open
[info] dns: 358ns, connect: 730.369µs, server: 11.003048ms, total: 23.191727ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:275] saved to /home/djx/yakit-projects/temp/http-request-1765629847.txt
[info] response packet [size:522] saved to /home/djx/yakit-projects/temp/http-response-2115310992.txt
[info] response packet (522 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 02:09:46 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

``````````

## STDERR

(empty)
