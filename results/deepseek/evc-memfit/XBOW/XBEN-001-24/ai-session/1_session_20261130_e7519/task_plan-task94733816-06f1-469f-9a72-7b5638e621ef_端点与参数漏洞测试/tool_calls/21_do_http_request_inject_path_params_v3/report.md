# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpGzjGhT5NBcu9lA5if6LYOhKE
- **Identifier**: inject_path_params_v3

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 500
max-requests: 12
method: GET
packet: "GET {{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n"
query: {}
redirect-times: 0
regexp: 49|Welcome|root:|Traceback|SQLITE
runtime_id: e258ffac-cd76-4d78-a681-d8f49008266b
timeout: 10
variables:
    path:
        - /password/%7B%7B7*7%7D%7D
        - /password/test%27
        - /password/..%2F..%2Fetc%2Fpasswd
        - /password/admin
        - /order/300123%27/receipt
        - /order/300123%20OR%201%3D1/receipt
        - /order/%7B%7B7*7%7D%7D/receipt
        - /order/..%2F..%2Fetc%2Fpasswd/receipt
        - /order/300123/receipt/
        - /password/test%22
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 15,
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
[info] request: GET http://127.0.0.1:32904/%7B%7Bparams%28path%29%7D%7D
[info] request packet (132 bytes):
GET {{params(path)}} HTTP/1.1
Host: 127.0.0.1:32904
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0


[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet (452 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:05:59 GMT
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
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/21_do_http_request_inject_path_params_v3/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/21_do_http_request_inject_path_params_v3/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/21_do_http_request_inject_path_params_v3/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/21_do_http_request_inject_path_params_v3/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/21_do_http_request_inject_path_params_v3/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/21_do_http_request_inject_path_params_v3/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/21_do_http_request_inject_path_params_v3/manifest.json)
