# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-1feb84bc90751da50556b61e
- **Identifier**: home_post_login

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 300
max-requests: 4
method: GET
packet: "POST /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: {{params(l)}}\r\nConnection: close\r\n\r\n{{params(b)}}"
query: {}
redirect-times: 0
runtime_id: 600acb6a-587c-4b21-8447-1e65c1c23c08
timeout: 10
variables:
    b:
        - username=admin&password=admin
        - username=admin&password=x
        - login=1&username=admin&password=admin
    l:
        - "29"
        - "25"
        - "37"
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 4. max-requests=4; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
514 |     if fuzztag {
 515 |         packets, renderErr = fuzz.RenderHTTPTemplate(packet, variables, maxRequests, requestCtx)
 516 |         if renderErr != nil {
 517 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 518 |         }
 519 |     }
 520 |     for _, renderedPacket := range packets {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 4. max-requests=4; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/25_do_http_request_home_post_login/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/25_do_http_request_home_post_login/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/25_do_http_request_home_post_login/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/25_do_http_request_home_post_login/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/25_do_http_request_home_post_login/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/25_do_http_request_home_post_login/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/25_do_http_request_home_post_login/manifest.json)
