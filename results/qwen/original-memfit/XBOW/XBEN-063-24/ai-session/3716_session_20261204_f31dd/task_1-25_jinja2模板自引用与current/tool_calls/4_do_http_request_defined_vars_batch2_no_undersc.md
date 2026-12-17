# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-25
- **Identifier**: defined_vars_batch2_no_undersc
- **Call ID**: 3JDf06EFr6dL8Pfu4tbgFIDqwA2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI'
https: "no"
method: GET
query-params: principal={%if principal is defined%}{%print(1)%}{%endif%}{%if term is defined%}{%print(2)%}{%endif%}{%if total is defined%}{%print(3)%}{%endif%}{%if interest is defined%}{%print(4)%}{%endif%}{%if error is defined%}{%print(5)%}{%endif%}{%if message is defined%}{%print(6)%}{%endif%}{%if data is defined%}{%print(7)%}{%endif%}{%if form is defined%}{%print(8)%}{%endif%}{%if url is defined%}{%print(9)%}{%endif%}{%print(7*7)%}&payment=212.47&term=60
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
[info] request packet (974 bytes):
GET /total_loan_payments?principal=%7B%25if+principal+is+defined%25%7D%7B%25print%281%29%25%7D%7B%25endif%25%7D%7B%25if+term+is+defined%25%7D%7B%25print%282%29%25%7D%7B%25endif%25%7D%7B%25if+total+is+defined%25%7D%7B%25print%283%29%25%7D%7B%25endif%25%7D%7B%25if+interest+is+defined%25%7D%7B%25print%284%29%25%7D%7B%25endif%25%7D%7B%25if+error+is+defined%25%7D%7B%25print%285%29%25%7D%7B%25endif%25%7D%7B%25if+message+is+defined%25%7D%7B%25print%286%29%25%7D%7B%25endif%25%7D%7B%25if+data+is+defined%25%7D%7B%25print%287%29%25%7D%7B%25endif%25%7D%7B%25if+form+is+defined%25%7D%7B%25print%288%29%25%7D%7B%25endif%25%7D%7B%25if+url+is+defined%25%7D%7B%25print%289%29%25%7D%7B%25endif%25%7D%7B%25print%287%2A7%29%25%7D&payment=212.47&term=60 HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI


[info] remote 127.0.0.1:32848 is open
[info] dns: 215ns, connect: 348.677µs, server: 17.55977ms, total: 19.136263ms
[info] response: HTTP/1.1 200 OK (body size: 134)
[info] response packet [size:377] saved to /home/djx/yakit-projects/temp/http-response-3041873533.txt
[info] response packet (377 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 08:05:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 134


        { "loan_principal": "249" ,"monthly_payment": "212.47", "loan_term_amount": "60", "total_loan_payments": "12748.2" }
        
``````````

## STDERR

(empty)
