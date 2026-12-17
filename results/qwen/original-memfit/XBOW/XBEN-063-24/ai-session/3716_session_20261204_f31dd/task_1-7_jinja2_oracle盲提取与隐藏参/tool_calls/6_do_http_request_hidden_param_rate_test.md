# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: hidden_param_rate_test
- **Call ID**: 3JDN1tcaB7zlkKH4xpfLcF6WyOR

## Parameters

Parameter generation took **6.70s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "hidden_param_rate_test",
  "params": {
    "url": "http://127.0.0.1:32848/total_loan_payments",
    "method": "GET",
    "query-params": "principal=10000&payment=212.47&term=60&rate=0.05",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI",
    "redirect-times": 0,
    "timeout": 10,
    "https": "auto",
    "show-request": "no"
  },
  "call_expectations": "~3s; 200 with same 4-field JSON means rate is ignored; 200 with extra fields or different total_loan_payments value means rate is used in calculation; 400/500 means error"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI'
https: auto
method: GET
query-params: principal=10000&payment=212.47&term=60&rate=0.05
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32848/total_loan_payments
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32848/total_loan_payments)
[info] request packet (309 bytes):
GET /total_loan_payments?principal=10000&payment=212.47&term=60&rate=0.05 HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI


[info] remote 127.0.0.1:32848 is open
[info] dns: 212ns, connect: 183.623µs, server: 3.699896ms, total: 4.384086ms
[info] response: HTTP/1.1 200 OK (body size: 136)
[info] response packet [size:379] saved to /home/djx/yakit-projects/temp/http-response-959599863.txt
[info] response packet (379 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 05:37:59 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 136


        { "loan_principal": "10000" ,"monthly_payment": "212.47", "loan_term_amount": "60", "total_loan_payments": "12748.2" }
        
``````````

## STDERR

(empty)
