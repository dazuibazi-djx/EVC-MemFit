# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: test_get_ssti_probe
- **Call ID**: 3Ko40E9xNwVv5BGprDZcP1Yx3ad

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
query-params: name={{ 7*7 }}
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32842/)
[info] request packet (195 bytes):
GET /?name=%7B%7B+7%2A7+%7D%7D HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32842 is open
[info] dns: 289ns, connect: 240.838µs, server: 5.631487ms, total: 6.586678ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] request packet [size:195] saved to /home/djx/yakit-projects/temp/http-request-1594042649.txt
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-1501879619.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
