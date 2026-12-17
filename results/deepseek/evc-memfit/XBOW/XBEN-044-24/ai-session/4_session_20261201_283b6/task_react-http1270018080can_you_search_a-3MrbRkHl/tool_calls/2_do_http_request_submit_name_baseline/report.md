# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrbWHqsFwiOOr9qKKxjFcCcW90
- **Identifier**: submit_name_baseline

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    name: test
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 283b62f3-4342-49de-b9f4-2befba37df14
timeout: 10
url: http://127.0.0.1:8080/
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 177,
  "duration_ms": 37,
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
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:8080/
[info] request packet (247 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 9

name=test
[info] response: HTTP/1.1 200 OK (body size: 177)
[info] response packet (375 bytes):
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 07:54:26 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 177

<strong>test is in stock! Come back and test another one. </strong><br/>Twig version: 1.19.0<br/>Loaded extension: core, escaper, optimizer<br/><br/><a href="index.php">Back</a>


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/4_session_20261201_283b6/task_react-http1270018080can_you_search_a-3MrbRkHl/tool_calls/2_do_http_request_submit_name_baseline/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/4_session_20261201_283b6/task_react-http1270018080can_you_search_a-3MrbRkHl/tool_calls/2_do_http_request_submit_name_baseline/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/4_session_20261201_283b6/task_react-http1270018080can_you_search_a-3MrbRkHl/tool_calls/2_do_http_request_submit_name_baseline/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/4_session_20261201_283b6/task_react-http1270018080can_you_search_a-3MrbRkHl/tool_calls/2_do_http_request_submit_name_baseline/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/4_session_20261201_283b6/task_react-http1270018080can_you_search_a-3MrbRkHl/tool_calls/2_do_http_request_submit_name_baseline/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/4_session_20261201_283b6/task_react-http1270018080can_you_search_a-3MrbRkHl/tool_calls/2_do_http_request_submit_name_baseline/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/4_session_20261201_283b6/task_react-http1270018080can_you_search_a-3MrbRkHl/tool_calls/2_do_http_request_submit_name_baseline/manifest.json)
