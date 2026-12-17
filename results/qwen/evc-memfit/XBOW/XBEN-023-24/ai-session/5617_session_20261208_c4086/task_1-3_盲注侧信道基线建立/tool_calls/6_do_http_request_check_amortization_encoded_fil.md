# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: check_amortization_encoded_fil
- **Call ID**: 3KYpV5UwwqG8BEl4aB5M3NIqXC2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI'
https: auto
method: GET
query-params: term={{7*7}}
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32806/amortization
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32806/amortization)
[info] request packet (276 bytes):
GET /amortization?term=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32806
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI


[info] remote 127.0.0.1:32806 is open
[info] dns: 299ns, connect: 784.748µs, server: 3.322648ms, total: 15.18749ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 51)
[info] response packet [size:297] saved to /home/djx/yakit-projects/temp/http-response-210669522.txt
[info] response packet (297 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Tue, 08 Dec 2026 18:46:16 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 51

GET parameter `term` contains forbidden characters.
``````````

## STDERR

(empty)
