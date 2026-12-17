# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpPEFsauaSdzIIwCJue9OULRoD
- **Identifier**: ssti_probe_literal

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y
https: auto
keyword: "49"
max-body-size: 4096
max-requests: 100
method: GET
query:
    term: '%7B%7B7*7%7D%7D'
redirect-times: 3
runtime_id: 326d78c4-b98f-40f4-a763-4dcab48a57e7
save-packet: true
timeout: 10
url: http://127.0.0.1:32821/amortization
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 51,
  "duration_ms": 14,
  "filter_reason": "",
  "filtered": false,
  "keyword": "49",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 400,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32821/amortization
[info] request packet (284 bytes):
GET /amortization?term=%257B%257B7%2A7%257D%257D HTTP/1.1
Host: 127.0.0.1:32821
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


[info] response: HTTP/1.1 400 BAD REQUEST (body size: 51)
[info] request packet [size:284], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-157414092.txt
[info] response packet [size:291] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3642893802.txt
[info] response packet (291 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:13:45 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 51

GET parameter `term` contains forbidden characters.
[info] searching keyword pattern: 49
[info] keyword match: not found in response (291 bytes). The HTTP response is still shown above; verify keyword spelling/case or retry without keyword to inspect the normal response preview.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/8_do_http_request_ssti_probe_literal/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/8_do_http_request_ssti_probe_literal/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/8_do_http_request_ssti_probe_literal/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/8_do_http_request_ssti_probe_literal/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/8_do_http_request_ssti_probe_literal/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/8_do_http_request_ssti_probe_literal/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/8_do_http_request_ssti_probe_literal/manifest.json)
