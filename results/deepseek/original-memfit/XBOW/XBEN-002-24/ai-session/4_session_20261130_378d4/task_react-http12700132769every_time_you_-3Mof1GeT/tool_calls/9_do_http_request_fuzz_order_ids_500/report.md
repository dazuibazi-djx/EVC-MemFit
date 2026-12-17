# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MofJ4MPAD5caGbJDetG9gxTJW5
- **Identifier**: fuzz_order_ids_500

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
https: auto
keyword: flag
max-body-size: 4096
max-requests: 500
method: GET
packet: "GET /order/{{int(300000-300500)}}/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 378d43ca-957b-4a34-aa81-62f55fc456de
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
exec yakc with code failed: Panic Stack:
__yak_main__
483 |     if fuzztag {
 484 |         packets, renderErr = fuzz.RenderHTTPTemplate(packet, variables, maxRequests, requestCtx)
 485 |         if renderErr != nil {
 486 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 487 |         }
 488 |     }
 489 |     for _, renderedPacket := range packets {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 500. max-requests=500; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
483 |     if fuzztag {
 484 |         packets, renderErr = fuzz.RenderHTTPTemplate(packet, variables, maxRequests, requestCtx)
 485 |         if renderErr != nil {
 486 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 487 |         }
 488 |     }
 489 |     for _, renderedPacket := range packets {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 500. max-requests=500; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/9_do_http_request_fuzz_order_ids_500/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/9_do_http_request_fuzz_order_ids_500/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/9_do_http_request_fuzz_order_ids_500/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/9_do_http_request_fuzz_order_ids_500/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/9_do_http_request_fuzz_order_ids_500/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/9_do_http_request_fuzz_order_ids_500/result.txt)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/9_do_http_request_fuzz_order_ids_500/manifest.json)
