# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-4
- **Identifier**: test_len_and_quote_chars
- **Call ID**: 3If3dDvX4AQmaH24lofq0orebtX

## Parameters

Parameter generation took **11.62s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_len_and_quote_chars",
  "call_expectations": "~3s, 若返回200且约1440B(4行)则len函数和单引号均可用; 若400则'或l/e/n被过滤; 若500则表达式通过过滤但执行出错",
  "params": {
    "url": "http://127.0.0.1:32793/amortization",
    "method": "GET",
    "query-params": "term=len('abcd')",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA'
https: auto
method: GET
query-params: term=len('abcd')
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
[info] request packet (278 bytes):
GET /amortization?term=len%28%27abcd%27%29 HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA


[info] remote 127.0.0.1:32793 is open
[info] dns: 214ns, connect: 202.839µs, server: 14.905121ms, total: 25.846324ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:278] saved to /home/djx/yakit-projects/temp/http-request-744131582.txt
[info] response packet [size:522] saved to /home/djx/yakit-projects/temp/http-response-2441261495.txt
[info] response packet (522 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 02:05:16 GMT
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
