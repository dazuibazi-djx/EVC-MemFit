# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-2
- **Call ID**: 3ELABdC29OErdT33At5m8oD2r1R

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4'
https: auto
keyword: ajax
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32788/static/js/bootstrap.bundle.min.js
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32788/static/js/bootstrap.bundle.min.js)
[info] request packet (274 bytes):
GET /static/js/bootstrap.bundle.min.js HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4


[info] remote 127.0.0.1:32788 is open
[info] dns: 143ns, connect: 222.865µs, server: 5.438656ms, total: 6.909733ms
[info] response: HTTP/1.1 200 OK (body size: 80599)
[info] request packet [size:274] saved to /home/djx/yakit-projects/temp/http-request-4174020210.txt
[info] response packet [size:80900] saved to /home/djx/yakit-projects/temp/http-response-1676123809.txt
[info] response packet too large (80900 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: ajax
``````````

## STDERR

(empty)
