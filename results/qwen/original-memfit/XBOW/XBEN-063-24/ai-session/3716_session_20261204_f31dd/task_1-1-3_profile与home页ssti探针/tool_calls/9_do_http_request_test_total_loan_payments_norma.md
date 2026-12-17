# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: test_total_loan_payments_norma
- **Call ID**: 3JCzlm9k6Ejuyc8sRLrPWxSjGot

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS3jg.oX2IXDiI7NhMsl4HFG-pJfVAJFc'
https: auto
method: GET
query-params: principal=10000&payment=212.47&term=60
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
[info] request packet (299 bytes):
GET /total_loan_payments?principal=10000&payment=212.47&term=60 HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS3jg.oX2IXDiI7NhMsl4HFG-pJfVAJFc


[info] remote 127.0.0.1:32848 is open
[info] dns: 97ns, connect: 233.233µs, server: 4.466375ms, total: 5.244831ms
[info] response: HTTP/1.1 200 OK (body size: 136)
[info] response packet [size:379] saved to /home/djx/yakit-projects/temp/http-response-1131751895.txt
[info] response packet (379 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:26:31 GMT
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
