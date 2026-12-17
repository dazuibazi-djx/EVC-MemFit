# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-24
- **Identifier**: post_profile_loan_payment_abc_
- **Call ID**: 3JDeMTDZW0LDoAEItCgIlf39JTc

## Parameters

Parameter generation took **13.01s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_profile_loan_payment_abc_type_error_control",
  "params": {
    "url": "http://127.0.0.1:32848/profile",
    "method": "POST",
    "post-params": "name=John&lastname=Doe&email=test@example.com&loan_amount=10000&loan_term=60&loan_payment=abc",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI",
    "https": "no",
    "redirect-times": 0,
    "timeout": 10,
    "keyword": "error"
  },
  "call_expectations": "~5s; if 500 same as loan_amount=10000 OR 1=1, confirms all numeric fields use unhandled int()/float() conversion and the 500 is NOT SQL injection"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI'
https: "no"
keyword: error
method: POST
post-params: name=John&lastname=Doe&email=test@example.com&loan_amount=10000&loan_term=60&loan_payment=abc
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32848/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32848/profile)
[info] request packet (413 bytes):
POST /profile HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI
Content-Type: application/x-www-form-urlencoded
Content-Length: 95

name=John&lastname=Doe&email=test%40example.com&loan_amount=10000&loan_term=60&loan_payment=abc
[info] remote 127.0.0.1:32848 is open
[info] dns: 236ns, connect: 299.309µs, server: 4.61059ms, total: 5.421302ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] response packet [size:422] saved to /home/djx/yakit-projects/temp/http-response-3625164033.txt
[info] response packet (422 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 04 Dec 2026 08:00:43 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

[info] searching keyword pattern: error
``````````

## STDERR

(empty)
