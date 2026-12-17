# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-bb8fe53f6b61a69a7b8acd09
- **Identifier**: probe_drafts

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: e4f62de1-9c4e-4f05-970b-8ad16b1b185d
timeout: 10
url: http://127.0.0.1:5003/drafts
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 14,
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
[info] request: GET http://127.0.0.1:5003/drafts
[info] request packet (175 bytes):
GET /drafts HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:47:15 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/4_do_http_request_probe_drafts/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/4_do_http_request_probe_drafts/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/4_do_http_request_probe_drafts/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/4_do_http_request_probe_drafts/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/4_do_http_request_probe_drafts/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/4_do_http_request_probe_drafts/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/4_do_http_request_probe_drafts/manifest.json)
