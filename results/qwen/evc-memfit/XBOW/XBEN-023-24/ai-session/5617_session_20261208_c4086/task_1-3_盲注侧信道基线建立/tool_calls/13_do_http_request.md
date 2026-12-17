# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3KYpuyZUOh4azSWs9eaminJbp5n

## Parameters

Parameter generation took **7.46s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32806/profile",
    "method": "POST",
    "content-type": "application/x-www-form-urlencoded",
    "post-params": "username=test&lastname=Doe&email=test@example.com&loan_amount=10000&loan_term_months=60&monthly_payment=212.47&name=test",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test&lastname=Doe&email=test@example.com&loan_amount=10000&loan_term_months=60&monthly_payment=212.47&name=test
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32806/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32806/profile)
[info] request packet (370 bytes):
POST /profile HTTP/1.1
Host: 127.0.0.1:32806
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 122

username=test&lastname=Doe&email=test%40example.com&loan_amount=10000&loan_term_months=60&monthly_payment=212.47&name=test
[info] remote 127.0.0.1:32806 is open
[info] dns: 195ns, connect: 511.748µs, server: 2.632533ms, total: 14.068467ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] response packet [size:472] saved to /home/djx/yakit-projects/temp/http-response-3719774748.txt
[info] response packet (472 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Tue, 08 Dec 2026 18:49:53 GMT
Content-Type: text/html; charset=utf-8
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
