# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-9
- **Identifier**: root_ssti_query_params
- **Call ID**: 3IxEc46roZvBX60Qdl1TXJJH8y4

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
query-params: q={{7*7}}&search={{7*7}}&name={{7*7}}&greeting={{7*7}}&js={{7*7}}
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/)
[info] request packet (286 bytes):
GET /?q=%7B%7B7%2A7%7D%7D&search=%7B%7B7%2A7%7D%7D&name=%7B%7B7%2A7%7D%7D&greeting=%7B%7B7%2A7%7D%7D&js=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32831 is open
[info] dns: 112ns, connect: 404.531µs, server: 6.733195ms, total: 8.448013ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-1283617287.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
