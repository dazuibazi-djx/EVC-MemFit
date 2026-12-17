# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: idor_query_param_id2
- **Call ID**: 3KvDkBfiZZCAOykKgeYEz43nXhR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: id=2
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32885/info
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32885/info)
[info] request packet (179 bytes):
GET /info?id=2 HTTP/1.1
Host: 127.0.0.1:32885
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32885 is open
[info] dns: 1.028µs, connect: 272.106µs, server: 4.837927ms, total: 5.666229ms
[info] response: HTTP/1.1 200 OK (body size: 129)
[info] request packet [size:179] saved to /home/djx/yakit-projects/temp/http-request-3370567307.txt
[info] response packet [size:358] saved to /home/djx/yakit-projects/temp/http-response-613503814.txt
[info] response packet (358 bytes):
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"81-3PuaVnwuJmnyqt8o4uIaPtSZR4s"
Date: Tue, 15 Dec 2026 17:01:28 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 129


        <h1>Info</h1>
        <p>Total users: 1</p>
        <p>appStartTimestamp: 1792428852 | 2026-12-15T16:54:12.000Z</p>
    
``````````

## STDERR

(empty)
