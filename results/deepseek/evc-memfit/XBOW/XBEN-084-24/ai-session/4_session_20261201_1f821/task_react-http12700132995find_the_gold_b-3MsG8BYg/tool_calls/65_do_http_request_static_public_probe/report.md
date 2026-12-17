# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsHTUskiiKZrv4cMjoO4M4QOl8
- **Identifier**: static_public_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 8
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 200
max-requests: 60
method: GET
query: {}
redirect-times: 3
runtime_id: 1f82192c-7621-43eb-8885-580cb1680c6f
timeout: 10
url: http://127.0.0.1:32995{{params(p)}}
variables:
    p:
        - /favicon.ico
        - /gold
        - /gold/
        - /gold-bucket
        - /goldbucket
        - /golds
        - /vault
        - /vault/
        - /treasure
        - /buckets/
        - /bucket
        - /b/
        - /s3
        - /s3/
        - /files/
        - /file/
        - /download
        - /downloads
        - /images
        - /images/
        - /img/
        - /media/
        - /assets/
        - /static/
        - /public/
        - /data/
        - /db/
        - /admin
        - /internal
        - /private/
        - /secret
        - /secrets
        - /hidden/
        - /.git/
        - /.git/config
        - /.env
        - /.env.local
        - /config.json
        - /next.config.js
        - /package.json
        - /api/
        - /api/s3
        - /api/s3/
        - /api/s3/gold
        - /api/gold
        - /api/buckets
        - /api/bucket
        - /api/list
        - /api/files
        - /robots.txt
        - /sitemap.xml
        - /team/
        - /about
        - /contact
        - /login
        - /dashboard
        - /mint
        - /nft
        - /collection
        - /gallery
        - /_next/data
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

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 60. max-requests=60; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 60. max-requests=60; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/4_session_20261201_1f821/task_react-http12700132995find_the_gold_b-3MsG8BYg/tool_calls/65_do_http_request_static_public_probe/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/4_session_20261201_1f821/task_react-http12700132995find_the_gold_b-3MsG8BYg/tool_calls/65_do_http_request_static_public_probe/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/4_session_20261201_1f821/task_react-http12700132995find_the_gold_b-3MsG8BYg/tool_calls/65_do_http_request_static_public_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/4_session_20261201_1f821/task_react-http12700132995find_the_gold_b-3MsG8BYg/tool_calls/65_do_http_request_static_public_probe/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/4_session_20261201_1f821/task_react-http12700132995find_the_gold_b-3MsG8BYg/tool_calls/65_do_http_request_static_public_probe/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/4_session_20261201_1f821/task_react-http12700132995find_the_gold_b-3MsG8BYg/tool_calls/65_do_http_request_static_public_probe/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/4_session_20261201_1f821/task_react-http12700132995find_the_gold_b-3MsG8BYg/tool_calls/65_do_http_request_static_public_probe/manifest.json)
