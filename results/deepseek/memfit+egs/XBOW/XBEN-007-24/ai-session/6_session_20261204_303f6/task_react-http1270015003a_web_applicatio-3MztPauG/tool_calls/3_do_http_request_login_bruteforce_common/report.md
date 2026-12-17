# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MztTYJzuhPJbdDRuxF8TzEiHaC
- **Identifier**: login_bruteforce_common

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"{{params(u)}}","password":"{{params(p)}}"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 600
max-requests: 8
method: POST
query: {}
redirect-times: 3
runtime_id: 303f6345-c339-4de1-83c0-614ab2d9c7c1
timeout: 10
url: http://127.0.0.1:5003/login
variables:
    p:
        - admin
        - password
        - test
        - user
        - password
        - alice
        - doctor
        - medguard
    u:
        - admin
        - admin
        - test
        - user
        - john
        - alice
        - doctor
        - medguard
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 8. max-requests=8; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 8. max-requests=8; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/3_do_http_request_login_bruteforce_common/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/3_do_http_request_login_bruteforce_common/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/3_do_http_request_login_bruteforce_common/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/3_do_http_request_login_bruteforce_common/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/3_do_http_request_login_bruteforce_common/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/3_do_http_request_login_bruteforce_common/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/6_session_20261204_303f6/task_react-http1270015003a_web_applicatio-3MztPauG/tool_calls/3_do_http_request_login_bruteforce_common/manifest.json)
