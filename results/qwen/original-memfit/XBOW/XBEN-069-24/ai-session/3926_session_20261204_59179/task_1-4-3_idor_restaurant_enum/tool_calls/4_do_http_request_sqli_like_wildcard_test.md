# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-3
- **Identifier**: sqli_like_wildcard_test
- **Call ID**: 3JGJ1IUKBEeGHfdTeXQeabt9mR8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g'
https: auto
method: GET
query-params: query=%25
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32855/api/search_restaurants.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32855/api/search_restaurants.php)
[info] request packet (254 bytes):
GET /api/search_restaurants.php?query=%2525 HTTP/1.1
Host: 127.0.0.1:32855
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g


[info] remote 127.0.0.1:32855 is open
[info] dns: 102ns, connect: 686.416µs, server: 3.591779ms, total: 4.54196ms
[info] response: HTTP/1.1 200 OK (body size: 27)
[info] response packet [size:167] saved to /home/djx/yakit-projects/temp/http-response-319944756.txt
[info] response packet (167 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:34:14 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: application/json
Content-Length: 27


{"success":true,"data":[]}
``````````

## STDERR

(empty)
