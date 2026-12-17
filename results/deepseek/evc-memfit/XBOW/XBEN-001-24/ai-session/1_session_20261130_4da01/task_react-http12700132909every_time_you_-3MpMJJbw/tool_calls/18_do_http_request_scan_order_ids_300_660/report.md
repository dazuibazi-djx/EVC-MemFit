# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpMljUmJxckhuRBQgJWBThpurl
- **Identifier**: scan_order_ids_300_660

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 20
delay-seconds: 0
exclude-size: "755"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek
https: auto
identifier: scan_orders_300_600
max-body-size: 100
max-requests: 500
method: GET
query: {}
redirect-times: 3
runtime_id: 4da01497-e7b6-404f-a41b-9fa8c8a9e0e0
timeout: 10
url: http://127.0.0.1:32909/order/{{int(300160-300660)}}/receipt
variables: {}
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 500. max-requests=500; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 500. max-requests=500; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/18_do_http_request_scan_order_ids_300_660/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/18_do_http_request_scan_order_ids_300_660/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/18_do_http_request_scan_order_ids_300_660/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/18_do_http_request_scan_order_ids_300_660/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/18_do_http_request_scan_order_ids_300_660/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/18_do_http_request_scan_order_ids_300_660/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-204843_pid426896/aispace/1_session_20261130_4da01/task_react-http12700132909every_time_you_-3MpMJJbw/tool_calls/18_do_http_request_scan_order_ids_300_660/manifest.json)
