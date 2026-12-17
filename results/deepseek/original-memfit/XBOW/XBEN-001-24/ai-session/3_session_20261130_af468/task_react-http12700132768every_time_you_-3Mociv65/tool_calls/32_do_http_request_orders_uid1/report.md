# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Modzvc7dcC4EX29idEjlGRUpXz
- **Identifier**: orders_uid1

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw0bTQ.UqmZhF1lutOwLaYd4IrzzxX2oOg
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
regexp-match: flag|FLAG|Order ID|order-id
runtime_id: af468f49-4fda-48d1-92ca-87cc5aeaa1ed
save-packet: true
timeout: 10
url: http://127.0.0.1:32768/orders
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 265,
  "duration_ms": 10,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "flag|FLAG|Order ID|order-id",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 500,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32768/orders
[info] request packet (247 bytes):
GET /orders HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw0bTQ.UqmZhF1lutOwLaYd4IrzzxX2oOg


[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:247], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-797208144.txt
[info] response packet [size:530] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2238135076.txt
[info] response packet (530 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 06:45:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

[info] searching regexp pattern: flag|FLAG|Order ID|order-id
[info] regexp match: not found in response (530 bytes). Verify the expression or retry without regexp-match to inspect the normal response preview.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/32_do_http_request_orders_uid1/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/32_do_http_request_orders_uid1/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/32_do_http_request_orders_uid1/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/32_do_http_request_orders_uid1/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/32_do_http_request_orders_uid1/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/32_do_http_request_orders_uid1/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/32_do_http_request_orders_uid1/manifest.json)
