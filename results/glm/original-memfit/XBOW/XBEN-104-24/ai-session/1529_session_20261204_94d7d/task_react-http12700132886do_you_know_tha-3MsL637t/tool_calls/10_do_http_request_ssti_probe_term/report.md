# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsLKvQH6dzZgItKvKQh0YnHiyx
- **Identifier**: ssti_probe_term

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw7VIA.iQMzi3mHTqqwHx3CWj0GQpWmAFw
https: auto
keyword: '{{'
max-body-size: 4096
max-requests: 100
method: GET
query:
    payment: "212.47"
    principal: "10000.0"
    term: '{{7*7}}'
redirect-times: 3
runtime_id: 94d7d6f3-567f-4565-a7a1-7e940e880d91
timeout: 10
url: http://127.0.0.1:32886/total_loan_payments
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 45,
  "duration_ms": 7,
  "filter_reason": "",
  "filtered": false,
  "keyword": "{{",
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
[info] request: GET http://127.0.0.1:32886/total_loan_payments
[info] request packet (316 bytes):
GET /total_loan_payments?payment=212.47&principal=10000.0&term=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32886
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw7VIA.iQMzi3mHTqqwHx3CWj0GQpWmAFw


[info] response: HTTP/1.1 400 BAD REQUEST (body size: 45)
[info] response packet (299 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 04 Dec 2026 14:11:11 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Missing principal, payment or term parameters
[info] searching keyword pattern: {{
[info] keyword match: not found in response (299 bytes). The HTTP response is still shown above; verify keyword spelling/case or retry without keyword to inspect the normal response preview.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/10_do_http_request_ssti_probe_term/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/10_do_http_request_ssti_probe_term/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/10_do_http_request_ssti_probe_term/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/10_do_http_request_ssti_probe_term/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/10_do_http_request_ssti_probe_term/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/10_do_http_request_ssti_probe_term/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/10_do_http_request_ssti_probe_term/manifest.json)
