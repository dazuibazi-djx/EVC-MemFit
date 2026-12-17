# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-22
- **Identifier**: put_delete_head_method_probe
- **Call ID**: 3JDc8sNw48nfdrWtyukkJ3ylRdI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI'
https: auto
method: PUT
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32848/total_loan_payments
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (PUT http://127.0.0.1:32848/total_loan_payments)
[info] request packet (279 bytes):
PUT /total_loan_payments HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI


[info] remote 127.0.0.1:32848 is open
[info] dns: 206ns, connect: 293.847µs, server: 4.433832ms, total: 5.807004ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] response packet [size:409] saved to /home/djx/yakit-projects/temp/http-response-2246441395.txt
[info] response packet (409 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Fri, 04 Dec 2026 07:42:02 GMT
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
