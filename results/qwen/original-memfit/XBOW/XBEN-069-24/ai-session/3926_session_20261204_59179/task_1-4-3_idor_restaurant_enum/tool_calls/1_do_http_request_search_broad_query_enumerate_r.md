# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-3
- **Identifier**: search_broad_query_enumerate_r
- **Call ID**: 3JGIkL3YXZl2rWHbkOGvO5e8Lck

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g'
https: auto
method: GET
query-params: query=
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32855/api/search_restaurants.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32855/api/search_restaurants.php)
[info] request packet (249 bytes):
GET /api/search_restaurants.php?query= HTTP/1.1
Host: 127.0.0.1:32855
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g


[info] remote 127.0.0.1:32855 is open
[info] dns: 202ns, connect: 159.658µs, server: 2.141082ms, total: 2.552075ms
[info] response: HTTP/1.1 200 OK (body size: 48)
[info] response packet [size:188] saved to /home/djx/yakit-projects/temp/http-response-1261477391.txt
[info] response packet (188 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:31:59 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: application/json
Content-Length: 48


{"success":false,"message":"No query provided"}
``````````

## STDERR

(empty)
