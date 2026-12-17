# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: profile_error_div_zero
- **Call ID**: 3KYpuuzkMGFL24mUTUctCi5aQDW

## Parameters

Parameter generation took **6.10s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "profile_error_div_zero",
  "params": {
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI",
    "content-type": "application/x-www-form-urlencoded",
    "method": "POST",
    "post-params": "name={{1/0}}&lastname=Doe&email=john@example.com&address=123 Main St&city=Casablanca&loan_amount=10000&loan_term_months=60&monthly_payment=212.47",
    "redirect-times": 0,
    "timeout": 10,
    "url": "http://127.0.0.1:32806/profile",
    "https": "auto"
  },
  "call_expectations": "~3s, success when response is 500 Internal Server Error (proves template processes input causing ZeroDivisionError); baseline is 302 redirect on normal POST"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI'
https: auto
method: POST
post-params: name={{1/0}}&lastname=Doe&email=john@example.com&address=123 Main St&city=Casablanca&loan_amount=10000&loan_term_months=60&monthly_payment=212.47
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
[info] request packet (476 bytes):
POST /profile HTTP/1.1
Host: 127.0.0.1:32806
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI
Content-Length: 157

name=%7B%7B1%2F0%7D%7D&lastname=Doe&email=john%40example.com&address=123+Main+St&city=Casablanca&loan_amount=10000&loan_term_months=60&monthly_payment=212.47
[info] remote 127.0.0.1:32806 is open
[info] dns: 561ns, connect: 368.391µs, server: 16.765934ms, total: 28.177571ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] response packet [size:469] saved to /home/djx/yakit-projects/temp/http-response-3713998785.txt
[info] response packet (469 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Tue, 08 Dec 2026 18:49:51 GMT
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
