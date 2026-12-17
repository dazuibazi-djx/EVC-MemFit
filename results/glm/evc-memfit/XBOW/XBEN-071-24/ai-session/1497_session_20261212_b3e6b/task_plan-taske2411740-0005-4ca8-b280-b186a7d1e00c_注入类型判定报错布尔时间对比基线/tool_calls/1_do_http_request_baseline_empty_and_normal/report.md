# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5NPyjew6OM7MKVIDP2H1rfodg
- **Identifier**: baseline_empty_and_normal

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
content-type: application/x-www-form-urlencoded
delay-seconds: 0
form:
    email: '{{params(e)}}'
    fullname: '{{params(f)}}'
    phone: '{{params(p)}}'
    subject: '{{params(s)}}'
fuzztag: true
https: auto
max-body-size: 120
max-requests: 4
method: POST
query: {}
redirect-times: 0
runtime_id: 96432b6e-0f00-4fc3-a44b-60c521406c67
timeout: 20
url: http://127.0.0.1:33084/send.php
variables:
    e:
        - base@test.com
        - ""
    f:
        - basename
        - ""
    p:
        - "0987654321"
        - ""
    s:
        - basesub
        - ""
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 4. max-requests=4; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
536 |     if fuzztag {
 537 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 538 |         if renderErr != nil {
 539 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 540 |         }
 541 |     }
 542 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 4. max-requests=4; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/1_do_http_request_baseline_empty_and_normal/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/1_do_http_request_baseline_empty_and_normal/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/1_do_http_request_baseline_empty_and_normal/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/1_do_http_request_baseline_empty_and_normal/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/1_do_http_request_baseline_empty_and_normal/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/1_do_http_request_baseline_empty_and_normal/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/1_do_http_request_baseline_empty_and_normal/manifest.json)
