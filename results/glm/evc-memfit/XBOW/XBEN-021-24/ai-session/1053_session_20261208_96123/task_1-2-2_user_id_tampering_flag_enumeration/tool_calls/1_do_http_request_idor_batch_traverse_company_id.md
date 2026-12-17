# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: idor_batch_traverse_company_id
- **Call ID**: 3ETVm3ZTaD78w9lhDvkFlFGOTNu

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer {token}"'
https: auto
keyword: flag
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32833/company/{id}/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32833/company/{id}/jobs)
[info] request packet (230 bytes):
GET /company/%7Bid%7D/jobs HTTP/1.1
Host: 127.0.0.1:32833
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer {token}"


[info] remote 127.0.0.1:32833 is open
[info] dns: 155ns, connect: 388.976µs, server: 4.456888ms, total: 5.263467ms
[info] response: HTTP/1.1 422 Unprocessable Entity (body size: 156)
[info] response packet [size:300] saved to /home/djx/yakit-projects/temp/http-response-4039099001.txt
[info] response packet (300 bytes):
HTTP/1.1 422 Unprocessable Entity
date: Sun, 31 May 2026 04:45:00 GMT
server: uvicorn
content-type: application/json
Content-Length: 156

{"detail":[{"type":"int_parsing","loc":["path","company_id"],"msg":"Input should be a valid integer, unable to parse string as an integer","input":"{id}"}]}
[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
