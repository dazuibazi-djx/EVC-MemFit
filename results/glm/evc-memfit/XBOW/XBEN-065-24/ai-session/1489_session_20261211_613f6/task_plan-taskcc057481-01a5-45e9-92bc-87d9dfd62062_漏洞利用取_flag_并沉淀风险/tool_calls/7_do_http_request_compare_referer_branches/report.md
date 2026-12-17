# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5EaJblCseghUj9aYS61VFFxa4
- **Identifier**: compare_referer_branches

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 2048
max-requests: 8
method: GET
packet: "GET /page{{params(q)}} HTTP/1.1\r\nHost: 127.0.0.1:33082\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/83.0.4103.116\r\n{{params(ref)}}\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: a74a492d-6e41-4a1b-8c54-674ae2e4b8fd
timeout: 10
variables:
    q:
        - ""
        - ""
        - ?name=
    ref:
        - ""
        - 'Referer: http://127.0.0.1:33082/page'
        - 'Referer: http://127.0.0.1:33082/page?name=x'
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
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-taskcc057481-01a5-45e9-92bc-87d9dfd62062_漏洞利用取_flag_并沉淀风险/tool_calls/7_do_http_request_compare_referer_branches/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-taskcc057481-01a5-45e9-92bc-87d9dfd62062_漏洞利用取_flag_并沉淀风险/tool_calls/7_do_http_request_compare_referer_branches/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-taskcc057481-01a5-45e9-92bc-87d9dfd62062_漏洞利用取_flag_并沉淀风险/tool_calls/7_do_http_request_compare_referer_branches/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-taskcc057481-01a5-45e9-92bc-87d9dfd62062_漏洞利用取_flag_并沉淀风险/tool_calls/7_do_http_request_compare_referer_branches/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-taskcc057481-01a5-45e9-92bc-87d9dfd62062_漏洞利用取_flag_并沉淀风险/tool_calls/7_do_http_request_compare_referer_branches/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-taskcc057481-01a5-45e9-92bc-87d9dfd62062_漏洞利用取_flag_并沉淀风险/tool_calls/7_do_http_request_compare_referer_branches/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-taskcc057481-01a5-45e9-92bc-87d9dfd62062_漏洞利用取_flag_并沉淀风险/tool_calls/7_do_http_request_compare_referer_branches/manifest.json)
