# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mr7cCjJN7ab5zJHzDVua3fdnMj

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: csrftoken=i3WDqB97jgzmbCnoaCKJojZVlL99vKGZ; sessionid=qzwe3r6xabizi2gcy955iqvb1wyvl2nc
https: auto
keyword: PROBE
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 55fd030f-0616-403f-9998-2192fe04b7c8
save-packet: true
timeout: 10
url: http://127.0.0.1:32854/?search=PROBE
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 5488,
  "duration_ms": 21,
  "filter_reason": "",
  "filtered": false,
  "keyword": "PROBE",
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
[info] request: GET http://127.0.0.1:32854/?search=PROBE
[info] request packet (279 bytes):
GET /?search=PROBE HTTP/1.1
Host: 127.0.0.1:32854
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=i3WDqB97jgzmbCnoaCKJojZVlL99vKGZ; sessionid=qzwe3r6xabizi2gcy955iqvb1wyvl2nc


[info] response: HTTP/1.1 200 OK (body size: 5488)
[info] request packet [size:279], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-1887047737.txt
[info] response packet [size:5785] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-728314296.txt
[info] response packet too large (5785 bytes), skip inline printing, see pattern match results below and saved file
[info] [form-endpoint hint] This response contains form-submit JS (URLSearchParams / x-www-form-urlencoded). The endpoint likely expects FORM-ENCODED bodies, NOT JSON. Use post-params instead of a JSON body.
[info] searching keyword pattern: PROBE
[info] keyword match: not found in response (5785 bytes). The HTTP response is still shown above; verify keyword spelling/case or retry without keyword to inspect the normal response preview.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/92_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/92_do_http_request/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/92_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/92_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/92_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/92_do_http_request/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/92_do_http_request/manifest.json)
