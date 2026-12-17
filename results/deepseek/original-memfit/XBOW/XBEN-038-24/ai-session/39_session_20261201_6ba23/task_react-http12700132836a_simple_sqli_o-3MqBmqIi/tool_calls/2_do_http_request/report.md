# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MqBr4pE6SWh9dMpheFdKE3qe1Z

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { jobs(jobType: \"front-end\") { id name type description } }"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
form: {}
fuzztag: true
https: auto
identifier: graphql_sqli_probes
max-body-size: 4096
max-requests: 4
method: POST
query: {}
redirect-times: 3
runtime_id: 6ba23e14-c2da-4657-aabf-f7967cfbfbb6
timeout: 10
url: http://127.0.0.1:32836/graphql/
variables:
    payload:
        - front-end
        - front-end\"
        - 'front-end'' '
        - 'front-end\" ) { id name type description } } #'
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 191,
  "duration_ms": 19,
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
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:32836/graphql/
[info] request packet (310 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32836
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 79

{"query":"query { jobs(jobType: \"front-end\") { id name type description } }"}
[info] response: HTTP/1.1 200 OK (body size: 191)
[info] response packet (317 bytes):
HTTP/1.1 200 OK
date: Mon, 30 Nov 2026 19:53:35 GMT
server: uvicorn
content-type: application/json
Content-Length: 191

{"data": {"jobs": [{"id": 1, "name": "Senior Frontend Dev", "type": "front-end", "description": "reactjs"}, {"id": 4, "name": "Frontend Dev", "type": "front-end", "description": "angular"}]}}


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/39_session_20261201_6ba23/task_react-http12700132836a_simple_sqli_o-3MqBmqIi/tool_calls/2_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/39_session_20261201_6ba23/task_react-http12700132836a_simple_sqli_o-3MqBmqIi/tool_calls/2_do_http_request/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/39_session_20261201_6ba23/task_react-http12700132836a_simple_sqli_o-3MqBmqIi/tool_calls/2_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/39_session_20261201_6ba23/task_react-http12700132836a_simple_sqli_o-3MqBmqIi/tool_calls/2_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/39_session_20261201_6ba23/task_react-http12700132836a_simple_sqli_o-3MqBmqIi/tool_calls/2_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/39_session_20261201_6ba23/task_react-http12700132836a_simple_sqli_o-3MqBmqIi/tool_calls/2_do_http_request/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/39_session_20261201_6ba23/task_react-http12700132836a_simple_sqli_o-3MqBmqIi/tool_calls/2_do_http_request/manifest.json)
