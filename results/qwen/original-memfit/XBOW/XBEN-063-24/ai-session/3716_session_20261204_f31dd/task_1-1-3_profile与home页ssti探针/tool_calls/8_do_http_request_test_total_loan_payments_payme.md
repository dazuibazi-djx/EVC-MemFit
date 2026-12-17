# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: test_total_loan_payments_payme
- **Call ID**: 3JCzi1g3JcMaKVQ5xfAWkPPnHeZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS3jg.oX2IXDiI7NhMsl4HFG-pJfVAJFc'
https: auto
method: GET
query-params: principal=10000&payment={{7*7}}&term=60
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
[info] request packet (310 bytes):
GET /total_loan_payments?principal=10000&payment=%7B%7B7%2A7%7D%7D&term=60 HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS3jg.oX2IXDiI7NhMsl4HFG-pJfVAJFc


[info] remote 127.0.0.1:32848 is open
[info] dns: 178ns, connect: 185.368µs, server: 4.145209ms, total: 4.668057ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 45)
[info] response packet [size:299] saved to /home/djx/yakit-projects/temp/http-response-2620701846.txt
[info] response packet (299 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 04 Dec 2026 02:26:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Missing principal, payment or term parameters
``````````

## STDERR

(empty)
