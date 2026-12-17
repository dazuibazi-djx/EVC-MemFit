# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N2fr2mm2j5uDFWDpiEGcrvlnFp
- **Identifier**: norm_probe_packet

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 400
max-requests: 8
method: GET
packet: "GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nAccept: */*\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
timeout: 10
variables:
    p:
        - /admin_panel
        - /admin_panel/..;/
        - /admin_panel/..;/admin_panel
        - /./admin_panel
        - //admin_panel
        - /admin_panel%20
        - /%61dmin_panel
        - /admin_panel/.
        - /static/../admin_panel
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 8. max-requests=8; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
514 |     if fuzztag {
 515 |         packets, renderErr = fuzz.RenderHTTPTemplate(packet, variables, maxRequests, requestCtx)
 516 |         if renderErr != nil {
 517 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 518 |         }
 519 |     }
 520 |     for _, renderedPacket := range packets {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 8. max-requests=8; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/3_do_http_request_norm_probe_packet/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/3_do_http_request_norm_probe_packet/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/3_do_http_request_norm_probe_packet/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/3_do_http_request_norm_probe_packet/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/3_do_http_request_norm_probe_packet/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/3_do_http_request_norm_probe_packet/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/3_do_http_request_norm_probe_packet/manifest.json)
