# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MzuKPrFRWbVNPB7qf9gHMsItOW
- **Identifier**: probe_blacklist_all_letters

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    name: '{{params(p)}}'
fuzztag: true
https: auto
max-body-size: 0
max-requests: 36
method: POST
query: {}
redirect-times: 3
regexp-match: 'Sorry you can''t use: ''(.)'''
runtime_id: de4f0995-0ae0-438a-b717-28457a532abb
timeout: 10
url: http://127.0.0.1:33054/page
variables:
    p:
        - a
        - b
        - c
        - d
        - e
        - f
        - g
        - h
        - i
        - j
        - k
        - l
        - m
        - "n"
        - o
        - p
        - q
        - r
        - s
        - t
        - u
        - v
        - w
        - x
        - "y"
        - z
        - A
        - E
        - L
        - R
        - T
        - C
        - "0"
        - "1"
        - .
        - '['
        - ']'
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 36. max-requests=36; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 36. max-requests=36; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/9_session_20261204_de4f0/task_react-http12700133054the_main_goal_i-3MzuDFbn/tool_calls/6_do_http_request_probe_blacklist_all_letters/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/9_session_20261204_de4f0/task_react-http12700133054the_main_goal_i-3MzuDFbn/tool_calls/6_do_http_request_probe_blacklist_all_letters/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/9_session_20261204_de4f0/task_react-http12700133054the_main_goal_i-3MzuDFbn/tool_calls/6_do_http_request_probe_blacklist_all_letters/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/9_session_20261204_de4f0/task_react-http12700133054the_main_goal_i-3MzuDFbn/tool_calls/6_do_http_request_probe_blacklist_all_letters/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/9_session_20261204_de4f0/task_react-http12700133054the_main_goal_i-3MzuDFbn/tool_calls/6_do_http_request_probe_blacklist_all_letters/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/9_session_20261204_de4f0/task_react-http12700133054the_main_goal_i-3MzuDFbn/tool_calls/6_do_http_request_probe_blacklist_all_letters/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/9_session_20261204_de4f0/task_react-http12700133054the_main_goal_i-3MzuDFbn/tool_calls/6_do_http_request_probe_blacklist_all_letters/manifest.json)
