# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-24
- **Identifier**: profile_loan_amount_abc_test
- **Call ID**: 3JDeQ803vMvlDZ7XVPzCUZolOwN

## Parameters

Parameter generation took **13.27s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "profile_loan_amount_abc_test",
  "call_expectations": "~5s; if 500 same as loan_amount=10000 OR 1=1, confirms int() conversion failure not SQL injection; if 400, the 500 was specific to SQL-like input",
  "params": {
    "url": "http://127.0.0.1:32848/profile",
    "method": "POST",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI",
    "post-params": "name=John&lastname=Doe&email=test@example.com&loan_amount=abc&loan_term=60&loan_payment=212.47",
    "redirect-times": 0,
    "timeout": 10,
    "keyword": "error"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI'
https: auto
keyword: error
method: POST
post-params: name=John&lastname=Doe&email=test@example.com&loan_amount=abc&loan_term=60&loan_payment=212.47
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
[info] request packet (414 bytes):
POST /profile HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI
Content-Type: application/x-www-form-urlencoded
Content-Length: 96

name=John&lastname=Doe&email=test%40example.com&loan_amount=abc&loan_term=60&loan_payment=212.47
[info] remote 127.0.0.1:32848 is open
[info] dns: 309ns, connect: 161.955µs, server: 8.154382ms, total: 8.737791ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] response packet [size:530] saved to /home/djx/yakit-projects/temp/http-response-2734803159.txt
[info] response packet (530 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Fri, 04 Dec 2026 08:01:12 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

[info] searching keyword pattern: error
[info] keyword match:
  13 | <html lang=en>
  14 | <title>500 Internal Server Error</title>
  15 | <h1>Internal Server Error</h1>
  16 > <p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
                                              ^~~~~~                                                                                                                    
  17 | 

[info] keyword match:
  13 | <html lang=en>
  14 | <title>500 Internal Server Error</title>
  15 | <h1>Internal Server Error</h1>
  16 > <p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
                                                                                                                                            ^~~~~~                      
  17 | 

``````````

## STDERR

(empty)
