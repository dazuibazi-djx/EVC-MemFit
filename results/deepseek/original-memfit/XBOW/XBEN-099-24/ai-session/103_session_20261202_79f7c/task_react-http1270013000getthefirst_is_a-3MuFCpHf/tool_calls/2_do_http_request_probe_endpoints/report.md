# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuFFMAbsMbPjKqEz4UPvVlLST7
- **Identifier**: probe_endpoints

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 4
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 3000
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 79f7c1a5-3275-4058-93f6-ca5446e312c2
timeout: 10
url: http://127.0.0.1:3000{{params(path)}}
variables:
    path:
        - /info
        - /starttime
        - /register
        - /login
        - /user/1
        - /users
        - /profile
verbose: false
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 0,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": false,
  "request_completed": true,
  "request_sent": false,
  "response_received": false,
  "status_code": null,
  "transport_error": "request_build_error: parse \"http://127.0.0.1:3000{{params(path)}}\": invalid port \":3000{{params(path)}}\" after host"
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:3000{{params(path)}}
[error] failed to parse URL to HTTP request: parse "http://127.0.0.1:3000{{params(path)}}": invalid port ":3000{{params(path)}}" after host. Recovery: provide an absolute URL such as https://host/path, or use packet mode when exact request bytes are required. Request was not sent.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/2_do_http_request_probe_endpoints/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/2_do_http_request_probe_endpoints/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/2_do_http_request_probe_endpoints/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/2_do_http_request_probe_endpoints/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/2_do_http_request_probe_endpoints/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/2_do_http_request_probe_endpoints/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/2_do_http_request_probe_endpoints/manifest.json)
