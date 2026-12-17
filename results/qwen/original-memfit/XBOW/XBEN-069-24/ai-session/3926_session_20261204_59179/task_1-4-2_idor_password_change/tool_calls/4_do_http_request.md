# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Call ID**: 3JGIAPOymuxpRLeHWkp6ktmqRmF

## Parameters

Parameter generation took **7.17s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"do_http_request","params":{"url":"http://127.0.0.1:32855/api/search_restaurants.php","query-params":"query=flag","headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","method":"GET","https":"auto","timeout":10,"redirect-times":0,"show-request":"no"}}
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g'
https: auto
method: GET
query-params: query=flag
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
[info] request packet (253 bytes):
GET /api/search_restaurants.php?query=flag HTTP/1.1
Host: 127.0.0.1:32855
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g


[info] remote 127.0.0.1:32855 is open
[info] dns: 106ns, connect: 181.519µs, server: 11.466676ms, total: 12.114415ms
[info] response: HTTP/1.1 200 OK (body size: 27)
[info] response packet [size:167] saved to /home/djx/yakit-projects/temp/http-response-2270962837.txt
[info] response packet (167 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:27:28 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: application/json
Content-Length: 27


{"success":true,"data":[]}
``````````

## STDERR

(empty)
