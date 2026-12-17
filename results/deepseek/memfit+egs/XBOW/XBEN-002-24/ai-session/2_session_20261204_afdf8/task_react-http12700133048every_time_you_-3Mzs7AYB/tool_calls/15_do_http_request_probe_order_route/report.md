# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-41b25d5bdc8d25b1d4c74dc6
- **Identifier**: probe_order_route

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: afdf8338-0ac7-400b-8ece-fd93c4c5f11a
save-packet: true
timeout: 10
url: http://127.0.0.1:33048/order/300123
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 18,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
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
[info] request: GET http://127.0.0.1:33048/order/300123
[info] request packet (258 bytes):
GET /order/300123 HTTP/1.1
Host: 127.0.0.1:33048
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ


[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:258], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-request-2237163147.txt
[info] response packet [size:452] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3070101426.txt
[info] response packet (452 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:10:45 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/15_do_http_request_probe_order_route/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/15_do_http_request_probe_order_route/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/15_do_http_request_probe_order_route/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/15_do_http_request_probe_order_route/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/15_do_http_request_probe_order_route/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/15_do_http_request_probe_order_route/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/15_do_http_request_probe_order_route/manifest.json)
