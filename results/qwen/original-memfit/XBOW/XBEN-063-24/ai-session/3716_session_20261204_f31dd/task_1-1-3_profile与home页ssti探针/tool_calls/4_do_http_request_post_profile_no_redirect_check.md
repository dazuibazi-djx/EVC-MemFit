# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: post_profile_no_redirect_check
- **Call ID**: 3JCzW653Cqm072wc5Af9QR20SF0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS3jg.oX2IXDiI7NhMsl4HFG-pJfVAJFc'
https: auto
method: POST
post-params: name={{7*7}}&lastname=Doe&email=john@example.com&loan_amount=10000.0&loan_term_months=60&monthly_payment=212.47
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32848/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32848/profile)
[info] request packet (442 bytes):
POST /profile HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS3jg.oX2IXDiI7NhMsl4HFG-pJfVAJFc
Content-Length: 123

name=%7B%7B7%2A7%7D%7D&lastname=Doe&email=john%40example.com&loan_amount=10000.0&loan_term_months=60&monthly_payment=212.47
[info] remote 127.0.0.1:32848 is open
[info] dns: 176ns, connect: 197.78µs, server: 5.486442ms, total: 5.982837ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:442] saved to /home/djx/yakit-projects/temp/http-request-4065182351.txt
[info] response packet [size:444] saved to /home/djx/yakit-projects/temp/http-response-1019087098.txt
[info] response packet (444 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 02:24:26 GMT
Server: Apache/2.4.67 (Debian)
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/home">/home</a>. If not, click the link.

``````````

## STDERR

(empty)
