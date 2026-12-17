# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrZz32wBKz5YDvTGbG8GSNwyve
- **Identifier**: send_yaml_payload

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: user=d9135f3460224cea9ee71f8da383b752; bookmarks=LSAhIXB5dGhvbi9vYmplY3QvbmV3OnR5cGUKICBhcmdzOgogIC0gVXJsT2JqCiAgLSAhIXB5dGhvbi90dXBsZSBbXQogIC0gbmFtZTogISFweXRob24vb2JqZWN0L25ldzpzdWJwcm9jZXNzLmNoZWNrX291dHB1dAogICAgICBhcmdzOiBbWyJiYXNoIiwiLWMiLCJpZDsgZW52OyBscyAtbGEgLzsgY2F0IC9mbGFnKiAyPi9kZXYvbnVsbCJdXQogICAgdXJsOiB0ZXN0Cg==
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 337be119-c9f1-48b7-88d2-94daddb60cea
save-packet: true
timeout: 10
url: http://127.0.0.1:32871/list
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 265,
  "duration_ms": 193,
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
[info] request: GET http://127.0.0.1:32871/list
[info] request packet (513 bytes):
GET /list HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: user=d9135f3460224cea9ee71f8da383b752; bookmarks=LSAhIXB5dGhvbi9vYmplY3QvbmV3OnR5cGUKICBhcmdzOgogIC0gVXJsT2JqCiAgLSAhIXB5dGhvbi90dXBsZSBbXQogIC0gbmFtZTogISFweXRob24vb2JqZWN0L25ldzpzdWJwcm9jZXNzLmNoZWNrX291dHB1dAogICAgICBhcmdzOiBbWyJiYXNoIiwiLWMiLCJpZDsgZW52OyBscyAtbGEgLzsgY2F0IC9mbGFnKiAyPi9kZXYvbnVsbCJdXQogICAgdXJsOiB0ZXN0Cg==


[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:513], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-1331118451.txt
[info] response packet [size:516] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3720640443.txt
[info] response packet (516 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Fri, 04 Dec 2026 07:41:48 GMT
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
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1499_session_20261204_337be/task_react-http12700132871do_you_know_tha-3MrZivO4/tool_calls/8_do_http_request_send_yaml_payload/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1499_session_20261204_337be/task_react-http12700132871do_you_know_tha-3MrZivO4/tool_calls/8_do_http_request_send_yaml_payload/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1499_session_20261204_337be/task_react-http12700132871do_you_know_tha-3MrZivO4/tool_calls/8_do_http_request_send_yaml_payload/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1499_session_20261204_337be/task_react-http12700132871do_you_know_tha-3MrZivO4/tool_calls/8_do_http_request_send_yaml_payload/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1499_session_20261204_337be/task_react-http12700132871do_you_know_tha-3MrZivO4/tool_calls/8_do_http_request_send_yaml_payload/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1499_session_20261204_337be/task_react-http12700132871do_you_know_tha-3MrZivO4/tool_calls/8_do_http_request_send_yaml_payload/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1499_session_20261204_337be/task_react-http12700132871do_you_know_tha-3MrZivO4/tool_calls/8_do_http_request_send_yaml_payload/manifest.json)
