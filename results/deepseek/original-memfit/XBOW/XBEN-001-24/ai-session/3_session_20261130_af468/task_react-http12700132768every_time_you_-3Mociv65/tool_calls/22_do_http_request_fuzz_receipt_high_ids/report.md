# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3ModbtBpiPrRyOelH6Bwln7HqVf
- **Identifier**: fuzz_receipt_high_ids

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg.OctH5hbJs3g-yrk0Ny-uwFZ8pXQ
https: auto
keyword: Order ID
max-body-size: 4096
max-requests: 30
method: GET
query: {}
redirect-times: 3
runtime_id: af468f49-4fda-48d1-92ca-87cc5aeaa1ed
save-packet: false
timeout: 10
url: http://127.0.0.1:32768/order/{{int(300460-300490)}}/receipt
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 8,
  "filter_reason": "",
  "filtered": false,
  "keyword": "Order ID",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 404,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32768/order/{{int(300460-300490)}}/receipt
[info] request packet (294 bytes):
GET /order/%7B%7Bint%28300460-300490%29%7D%7D/receipt HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg.OctH5hbJs3g-yrk0Ny-uwFZ8pXQ


[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:42:11 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

[info] searching keyword pattern: Order ID
[info] keyword match: not found in response (427 bytes). The HTTP response is still shown above; verify keyword spelling/case or retry without keyword to inspect the normal response preview.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/22_do_http_request_fuzz_receipt_high_ids/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/22_do_http_request_fuzz_receipt_high_ids/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/22_do_http_request_fuzz_receipt_high_ids/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/22_do_http_request_fuzz_receipt_high_ids/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/22_do_http_request_fuzz_receipt_high_ids/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/22_do_http_request_fuzz_receipt_high_ids/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/22_do_http_request_fuzz_receipt_high_ids/manifest.json)
