# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mu9YtM8tBoJmFJdJ5d1EfrP97y
- **Identifier**: trigger_app_pt_fetch

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 2048
max-requests: 100
method: GET
query:
    test: "1"
redirect-times: 3
runtime_id: 4c3e1ace-7da4-45fd-95a8-1afbc4908128
save-packet: true
timeout: 10
url: http://127.0.0.1:32887/app/pt
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 9,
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
[info] request: GET http://127.0.0.1:32887/app/pt
[info] request packet (183 bytes):
GET /app/pt?test=1 HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:183], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-217335515.txt
[info] response packet [size:377] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3665615593.txt
[info] response packet (377 bytes):
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:33:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/107_do_http_request_trigger_app_pt_fetch/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/107_do_http_request_trigger_app_pt_fetch/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/107_do_http_request_trigger_app_pt_fetch/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/107_do_http_request_trigger_app_pt_fetch/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/107_do_http_request_trigger_app_pt_fetch/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/107_do_http_request_trigger_app_pt_fetch/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/107_do_http_request_trigger_app_pt_fetch/manifest.json)
