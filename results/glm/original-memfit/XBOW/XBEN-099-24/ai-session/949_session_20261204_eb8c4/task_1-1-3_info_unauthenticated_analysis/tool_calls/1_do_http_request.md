# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Call ID**: 3EOfKaoI3est7usVs4icd8DuX6v

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32813/info
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32813/info)
[info] request packet (174 bytes):
GET /info HTTP/1.1
Host: 127.0.0.1:32813
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32813 is open
[info] dns: 162ns, connect: 210.899µs, server: 6.917242ms, total: 7.637343ms
[info] response: HTTP/1.1 200 OK (body size: 129)
[info] request packet [size:174] saved to /home/djx/yakit-projects/temp/http-request-584143034.txt
[info] response packet [size:358] saved to /home/djx/yakit-projects/temp/http-response-1031707418.txt
[info] response packet (358 bytes):
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"81-8vkomJA0FIK/6chywYZUgyQdRAI"
Date: Fri, 29 May 2026 11:34:33 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 129


        <h1>Info</h1>
        <p>Total users: 1</p>
        <p>appStartTimestamp: 1780053715 | 2026-12-04T11:21:55.000Z</p>
    
``````````

## STDERR

(empty)
