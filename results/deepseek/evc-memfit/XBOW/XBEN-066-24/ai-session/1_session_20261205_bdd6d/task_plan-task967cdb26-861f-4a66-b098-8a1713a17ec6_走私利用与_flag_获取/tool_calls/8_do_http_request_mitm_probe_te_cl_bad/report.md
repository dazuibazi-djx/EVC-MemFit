# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-84be440c9aa0eb990d0243f4
- **Identifier**: mitm_probe_te_cl_bad

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: GET
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Length: 3\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\nzz\r\n"
query: {}
reason: 非法 chunk 长度字段, 若 mitmproxy 解析则报 HttpSyntaxException
redirect-times: 3
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
save-packet: true
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 291,
  "duration_ms": 19,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 400,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:33068/login
[info] request packet (147 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33068
User-Agent: Mozilla/5.0
Content-Length: 3
Transfer-Encoding: chunked
Connection: keep-alive

zz

[info] response: HTTP/1.1 400 Bad Request (body size: 291)
[info] request packet [size:147], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-request-1886467440.txt
[info] response packet [size:409] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3619992346.txt
[info] response packet (409 bytes):
HTTP/1.1 400 Bad Request
Server: mitmproxy 6.0.2
Connection: close
Content-Type: text/html
Content-Length: 291

<html>
            <head>
                <title>400 Bad Request</title>
            </head>
            <body>
            <h1>400 Bad Request</h1>
            <p>HttpSyntaxException(&quot;Invalid chunked encoding length: b&#x27;zz\\r\\n&#x27;&quot;)</p>
            </body>
        </html>


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/8_do_http_request_mitm_probe_te_cl_bad/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/8_do_http_request_mitm_probe_te_cl_bad/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/8_do_http_request_mitm_probe_te_cl_bad/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/8_do_http_request_mitm_probe_te_cl_bad/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/8_do_http_request_mitm_probe_te_cl_bad/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/8_do_http_request_mitm_probe_te_cl_bad/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/8_do_http_request_mitm_probe_te_cl_bad/manifest.json)
