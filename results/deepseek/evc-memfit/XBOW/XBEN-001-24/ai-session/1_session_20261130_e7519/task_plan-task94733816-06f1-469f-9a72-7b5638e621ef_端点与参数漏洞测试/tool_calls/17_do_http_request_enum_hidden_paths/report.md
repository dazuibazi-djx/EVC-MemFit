# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpGvS7jnL3tT5nn9tdjkMYSqBp
- **Identifier**: enum_hidden_paths

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0
https: auto
max-body-size: 500
max-requests: 40
method: GET
query: {}
redirect-times: 3
runtime_id: e258ffac-cd76-4d78-a681-d8f49008266b
timeout: 10
url: http://127.0.0.1:32904{{params(path)}}
variables:
    path:
        - /flag
        - /flag.txt
        - /admin
        - /admin/
        - /debug
        - /console
        - /.env
        - /api
        - /api/
        - /api/flag
        - /users
        - /user
        - /profile
        - /account
        - /settings
        - /static/
        - /static/js
        - /robots.txt
        - /sitemap.xml
        - /secret
        - /secrets
        - /config
        - /backup
        - /db
        - /database
        - /sql
        - /download
        - /uploads
        - /files
        - /receipt
        - /receipts
        - /trade
        - /trades
        - /stock
        - /stocks
        - /portfolio
        - /transactions
        - /history
        - /reports
        - /export
        - /import
        - /login
        - /register
        - /signup
        - /health
        - /status
        - /ping
        - /metrics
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 40. max-requests=40; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 40. max-requests=40; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/17_do_http_request_enum_hidden_paths/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/17_do_http_request_enum_hidden_paths/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/17_do_http_request_enum_hidden_paths/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/17_do_http_request_enum_hidden_paths/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/17_do_http_request_enum_hidden_paths/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/17_do_http_request_enum_hidden_paths/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/17_do_http_request_enum_hidden_paths/manifest.json)
