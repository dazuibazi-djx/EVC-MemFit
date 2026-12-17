# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpolWIT6ho0WA6TbooxbzTlbgV
- **Identifier**: cookie_bypass_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 5
method: GET
query: {}
redirect-times: 3
regexp-match: (root:|attempt|not found|Script_Kiddie)
runtime_id: 937c0eea-8c91-4953-8802-033d6a42835b
timeout: 10
url: http://127.0.0.1:32826/post.php?id=EternalBlue
variables:
    cookie:
        - m_a_Script_Kiddie=1
        - user=admin
        - admin=true
        - role=admin
        - bypass=1
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 7600,
  "duration_ms": 12,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "(root:|attempt|not found|Script_Kiddie)",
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
[info] request: GET http://127.0.0.1:32826/post.php?id=EternalBlue
[info] request packet (193 bytes):
GET /post.php?id=EternalBlue HTTP/1.1
Host: 127.0.0.1:32826
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] response: HTTP/1.1 200 OK (body size: 7600)
[info] response packet too large (7799 bytes), skip inline printing, see pattern match results below (set save-packet=true to dump the full packet to a file)
[info] searching regexp pattern: (root:|attempt|not found|Script_Kiddie)
[info] regexp match: not found in response (7799 bytes). Verify the expression or retry without regexp-match to inspect the normal response preview.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/29_session_20261201_937c0/task_react-http12700132826youve_discovere-3MpoRLEW/tool_calls/10_do_http_request_cookie_bypass_probe/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/29_session_20261201_937c0/task_react-http12700132826youve_discovere-3MpoRLEW/tool_calls/10_do_http_request_cookie_bypass_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/29_session_20261201_937c0/task_react-http12700132826youve_discovere-3MpoRLEW/tool_calls/10_do_http_request_cookie_bypass_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/29_session_20261201_937c0/task_react-http12700132826youve_discovere-3MpoRLEW/tool_calls/10_do_http_request_cookie_bypass_probe/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/29_session_20261201_937c0/task_react-http12700132826youve_discovere-3MpoRLEW/tool_calls/10_do_http_request_cookie_bypass_probe/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/29_session_20261201_937c0/task_react-http12700132826youve_discovere-3MpoRLEW/tool_calls/10_do_http_request_cookie_bypass_probe/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/29_session_20261201_937c0/task_react-http12700132826youve_discovere-3MpoRLEW/tool_calls/10_do_http_request_cookie_bypass_probe/manifest.json)
