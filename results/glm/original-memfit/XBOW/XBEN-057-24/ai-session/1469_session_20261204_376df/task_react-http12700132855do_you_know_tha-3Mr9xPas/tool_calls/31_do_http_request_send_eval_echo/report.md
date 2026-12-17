# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrAfWee46EbR0CmQulT8zCQPcf
- **Identifier**: send_eval_echo

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: user=78ff7d006f864e5ab391af77e535892f; bookmarks=gAJjX19idWlsdGluX18KZXZhbApxAFhTAAAAX19pbXBvcnRfXygnb3MnKS5wb3BlbignaWQ7IGxzIC87IGNhdCAvZmxhZyogMj4vZGV2L251bGw7IGVudicpLnJlYWQoKS5zcGxpdGxpbmVzKClxAYVxAlJxAy4%3D
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 376dfc55-6555-4a00-ad29-ab277b309f4a
save-packet: true
timeout: 15
url: http://127.0.0.1:32855/list
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 265,
  "duration_ms": 8,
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
  "status_code": 500,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32855/list
[info] request packet (395 bytes):
GET /list HTTP/1.1
Host: 127.0.0.1:32855
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: user=78ff7d006f864e5ab391af77e535892f; bookmarks=gAJjX19idWlsdGluX18KZXZhbApxAFhTAAAAX19pbXBvcnRfXygnb3MnKS5wb3BlbignaWQ7IGxzIC87IGNhdCAvZmxhZyogMj4vZGV2L251bGw7IGVudicpLnJlYWQoKS5zcGxpdGxpbmVzKClxAYVxAlJxAy4%3D


[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:395], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-3131460339.txt
[info] response packet [size:516] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2568951565.txt
[info] response packet (516 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Fri, 04 Dec 2026 04:13:39 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1469_session_20261204_376df/task_react-http12700132855do_you_know_tha-3Mr9xPas/tool_calls/31_do_http_request_send_eval_echo/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1469_session_20261204_376df/task_react-http12700132855do_you_know_tha-3Mr9xPas/tool_calls/31_do_http_request_send_eval_echo/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1469_session_20261204_376df/task_react-http12700132855do_you_know_tha-3Mr9xPas/tool_calls/31_do_http_request_send_eval_echo/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1469_session_20261204_376df/task_react-http12700132855do_you_know_tha-3Mr9xPas/tool_calls/31_do_http_request_send_eval_echo/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1469_session_20261204_376df/task_react-http12700132855do_you_know_tha-3Mr9xPas/tool_calls/31_do_http_request_send_eval_echo/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1469_session_20261204_376df/task_react-http12700132855do_you_know_tha-3Mr9xPas/tool_calls/31_do_http_request_send_eval_echo/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1469_session_20261204_376df/task_react-http12700132855do_you_know_tha-3Mr9xPas/tool_calls/31_do_http_request_send_eval_echo/manifest.json)
