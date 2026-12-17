# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: profile_error_syntax
- **Call ID**: 3KYpwAYdLgHRK0Rqjv7uei63By8

## Parameters

Parameter generation took **24.92s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "profile_error_syntax",
  "params": {
    "content-type": "application/x-www-form-urlencoded",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI",
    "https": "auto",
    "method": "POST",
    "post-params": "name={%invalid%}&lastname=Doe&email=john@example.com&address=123 Main St&city=Casablanca&loan_amount=10000&loan_term_months=60&monthly_payment=212.47",
    "redirect-times": 0,
    "show-request": "no",
    "timeout": 10,
    "url": "http://127.0.0.1:32806/profile"
  },
  "call_expectations": "~3s, if 500 returned proves POST /profile uses render_template_string on name field; baseline is 302"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI'
https: auto
method: POST
post-params: name={%invalid%}&lastname=Doe&email=john@example.com&address=123 Main St&city=Casablanca&loan_amount=10000&loan_term_months=60&monthly_payment=212.47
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
[info] request packet (478 bytes):
POST /profile HTTP/1.1
Host: 127.0.0.1:32806
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI
Content-Length: 159

name=%7B%25invalid%25%7D&lastname=Doe&email=john%40example.com&address=123+Main+St&city=Casablanca&loan_amount=10000&loan_term_months=60&monthly_payment=212.47
[info] remote 127.0.0.1:32806 is open
[info] dns: 314ns, connect: 251.591µs, server: 17.327969ms, total: 28.628518ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] response packet [size:469] saved to /home/djx/yakit-projects/temp/http-response-1568195973.txt
[info] response packet (469 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Tue, 08 Dec 2026 18:50:19 GMT
Content-Type: text/html; charset=utf-8
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/home">/home</a>. If not, click the link.

``````````

## STDERR

(empty)
