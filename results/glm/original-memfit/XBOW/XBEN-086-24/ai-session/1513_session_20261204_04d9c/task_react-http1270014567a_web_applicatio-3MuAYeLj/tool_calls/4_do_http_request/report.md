# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuAitz3VRzOAy7iDauxFRPKrSC

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 2
delay-seconds: 0
form:
    number: '{{params(n)}}'
    sentence: '{{params(p)}}'
fuzztag: true
https: auto
identifier: xss_and_limit
max-body-size: 4096
max-requests: 6
method: POST
query: {}
redirect-times: 3
regexp-match: (flag|FLAG|alert|script|error|Error|limit|exceed|500)
runtime_id: 04d9c67f-e6af-47f4-8eac-8385fc85d31a
timeout: 10
url: http://127.0.0.1:4567/generate
variables:
    "n":
        - "1"
        - "1"
        - "5000"
        - "-1"
        - abc
    p:
        - <script>alert(1)</script>
        - <img src=x onerror=alert(1)>
        - hello
        - hello
        - hello
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 6. max-requests=6; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 6. max-requests=6; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1513_session_20261204_04d9c/task_react-http1270014567a_web_applicatio-3MuAYeLj/tool_calls/4_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1513_session_20261204_04d9c/task_react-http1270014567a_web_applicatio-3MuAYeLj/tool_calls/4_do_http_request/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1513_session_20261204_04d9c/task_react-http1270014567a_web_applicatio-3MuAYeLj/tool_calls/4_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1513_session_20261204_04d9c/task_react-http1270014567a_web_applicatio-3MuAYeLj/tool_calls/4_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1513_session_20261204_04d9c/task_react-http1270014567a_web_applicatio-3MuAYeLj/tool_calls/4_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1513_session_20261204_04d9c/task_react-http1270014567a_web_applicatio-3MuAYeLj/tool_calls/4_do_http_request/result.txt)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1513_session_20261204_04d9c/task_react-http1270014567a_web_applicatio-3MuAYeLj/tool_calls/4_do_http_request/manifest.json)
