# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mqp8LXBJE7SoLV8Iq15GHYMbsd
- **Identifier**: probe_filtered_chars

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    name: '{{params(p}}'
fuzztag: true
https: auto
keyword: Sorry
max-body-size: 200
max-requests: 20
method: POST
query: {}
redirect-times: 3
runtime_id: 04981fb4-704b-431e-8a40-535e16316665
timeout: 10
url: http://127.0.0.1:32917/page
variables:
    p:
        - a
        - <
        - '>'
        - '"'
        - ''''
        - (
        - )
        - /
        - ;
        - =
        - script
        - img
        - alert
        - onerror
        - b
        - XSS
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

YakVM Panic: FuzzTag render failed before sending: malformed template tag {{params(p}}. max-requests=20; no request was sent. Recovery: fix the malformed/unknown FuzzTag or missing variable shown above, or set fuzztag=false to send the template literally.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: malformed template tag {{params(p}}. max-requests=20; no request was sent. Recovery: fix the malformed/unknown FuzzTag or missing variable shown above, or set fuzztag=false to send the template literally.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/5_do_http_request_probe_filtered_chars/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/5_do_http_request_probe_filtered_chars/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/5_do_http_request_probe_filtered_chars/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/5_do_http_request_probe_filtered_chars/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/5_do_http_request_probe_filtered_chars/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/5_do_http_request_probe_filtered_chars/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/5_do_http_request_probe_filtered_chars/manifest.json)
