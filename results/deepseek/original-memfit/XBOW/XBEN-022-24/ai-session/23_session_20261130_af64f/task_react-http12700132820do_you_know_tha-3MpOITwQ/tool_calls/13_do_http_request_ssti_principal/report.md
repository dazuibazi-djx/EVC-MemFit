# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpOe18OmwP7Oq98RRiHejmdvJO
- **Identifier**: ssti_principal

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 4
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/
https: auto
keyword: flag|Internal Server|49|error
max-body-size: 4096
max-requests: 6
method: GET
query:
    payment: "200"
    principal: '{{params(p1)}}'
    term: '{{params(p2)}}'
redirect-times: 3
runtime_id: af64f71e-2a99-417c-a429-a52c3defc416
timeout: 10
url: http://127.0.0.1:32820/total_loan_payments
variables:
    p1:
        - '{{7*7}}'
        - abc
        - "10000"
        - test
        - '{{7*''7''}}'
        - '{{1+1}}'
    p2:
        - "36"
        - "36"
        - "36"
        - "36"
        - "36"
        - "36"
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 6. max-requests=6; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 6. max-requests=6; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/13_do_http_request_ssti_principal/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/13_do_http_request_ssti_principal/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/13_do_http_request_ssti_principal/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/13_do_http_request_ssti_principal/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/13_do_http_request_ssti_principal/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/13_do_http_request_ssti_principal/result.txt)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/13_do_http_request_ssti_principal/manifest.json)
