# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: post_total_loan_payments_check
- **Call ID**: 3JDJEMuXtmgu92E5YOPbAQCqC4m

## Parameters

Parameter generation took **6.26s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_total_loan_payments_check_method",
  "params": {
    "url": "http://127.0.0.1:32848/total_loan_payments",
    "method": "POST",
    "post-params": "principal=10000&payment=212.47&term=60",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~3s; if 200 with JSON response then endpoint accepts POST (different attack surface); if 405 METHOD NOT ALLOWED then GET-only; if 302 then auth issue"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI'
https: auto
method: POST
post-params: principal=10000&payment=212.47&term=60
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32848/total_loan_payments
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32848/total_loan_payments)
[info] request packet (368 bytes):
POST /total_loan_payments HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI
Content-Type: application/x-www-form-urlencoded
Content-Length: 38

principal=10000&payment=212.47&term=60
[info] remote 127.0.0.1:32848 is open
[info] dns: 107ns, connect: 241.099µs, server: 4.08772ms, total: 5.13313ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] response packet [size:409] saved to /home/djx/yakit-projects/temp/http-response-1888568195.txt
[info] response packet (409 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Fri, 04 Dec 2026 05:06:43 GMT
Server: Apache/2.4.67 (Debian)
Allow: OPTIONS, HEAD, GET
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
