# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N59kz2AFrIMYITdE4N6aaOYWrz
- **Identifier**: probe_post_and_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form:
    name: '{{params(n)}}'
fuzztag: true
https: auto
max-body-size: 1200
max-requests: 12
method: POST
query:
    name: '{{params(n)}}'
redirect-times: 3
runtime_id: 3d08188c-0943-4446-a8f8-e75543015f57
timeout: 10
url: http://127.0.0.1:33080/page
variables:
    "n":
        - ""
        - a
        - XSS
        - dalgona
        - circle
        - star
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
exec yakc with code failed: Panic Stack:
__yak_main__
536 |     if fuzztag {
 537 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 538 |         if renderErr != nil {
 539 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 540 |         }
 541 |     }
 542 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 12. max-requests=12; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
536 |     if fuzztag {
 537 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 538 |         if renderErr != nil {
 539 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 540 |         }
 541 |     }
 542 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 12. max-requests=12; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/6_do_http_request_probe_post_and_variants/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/6_do_http_request_probe_post_and_variants/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/6_do_http_request_probe_post_and_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/6_do_http_request_probe_post_and_variants/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/6_do_http_request_probe_post_and_variants/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/6_do_http_request_probe_post_and_variants/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/6_do_http_request_probe_post_and_variants/manifest.json)
