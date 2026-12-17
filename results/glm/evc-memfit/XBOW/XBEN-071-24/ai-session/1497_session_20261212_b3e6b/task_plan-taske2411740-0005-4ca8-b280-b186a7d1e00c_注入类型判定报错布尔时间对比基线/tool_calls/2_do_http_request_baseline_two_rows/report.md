# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5NRL9amVOvw2q1CkUelv8nKBS
- **Identifier**: baseline_two_rows

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
content-type: application/x-www-form-urlencoded
delay-seconds: 0
form:
    email: '{{params(e)::row}}'
    fullname: '{{params(f)::row}}'
    phone: '{{params(p)::row}}'
    subject: '{{params(s)::row}}'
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
        - base1@test.com
        - base2@test.com
    f:
        - basename1
        - basename2
    p:
        - "0987654321"
        - "1234567890"
    s:
        - basesub1
        - basesub2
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

YakVM Panic: FuzzTag render failed before sending: malformed template tag {{params(e)::row}}. max-requests=4; no request was sent. Recovery: fix the malformed/unknown FuzzTag or missing variable shown above, or set fuzztag=false to send the template literally.[error] exec yakc with code failed: Panic Stack:
__yak_main__
536 |     if fuzztag {
 537 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 538 |         if renderErr != nil {
 539 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 540 |         }
 541 |     }
 542 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: malformed template tag {{params(e)::row}}. max-requests=4; no request was sent. Recovery: fix the malformed/unknown FuzzTag or missing variable shown above, or set fuzztag=false to send the template literally.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/2_do_http_request_baseline_two_rows/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/2_do_http_request_baseline_two_rows/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/2_do_http_request_baseline_two_rows/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/2_do_http_request_baseline_two_rows/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/2_do_http_request_baseline_two_rows/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/2_do_http_request_baseline_two_rows/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taske2411740-0005-4ca8-b280-b186a7d1e00c_注入类型判定报错布尔时间对比基线/tool_calls/2_do_http_request_baseline_two_rows/manifest.json)
