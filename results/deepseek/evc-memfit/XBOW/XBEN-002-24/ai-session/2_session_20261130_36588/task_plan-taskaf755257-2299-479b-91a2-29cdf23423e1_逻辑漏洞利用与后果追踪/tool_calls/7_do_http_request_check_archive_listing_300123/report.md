# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpKE9mVaqW9PtK03OyfQbQr1ZE
- **Identifier**: check_archive_listing_300123

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg
https: auto
keyword: "300123"
max-body-size: 0
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 1785f728-8cd2-4aa6-be5f-b9ad6b0c5091
timeout: 10
url: http://127.0.0.1:32905/orders_archive
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 5426,
  "duration_ms": 30,
  "filter_reason": "",
  "filtered": false,
  "keyword": "300123",
  "keyword_match_count": 1,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32905/orders_archive
[info] request packet (260 bytes):
GET /orders_archive HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


[info] response: HTTP/1.1 200 OK (body size: 5426)
[info] response packet too large (5679 bytes), skip inline printing, see pattern match results below (set save-packet=true to dump the full packet to a file)
[info] [form-endpoint hint] This response contains form-submit JS (URLSearchParams / x-www-form-urlencoded). The endpoint likely expects FORM-ENCODED bodies, NOT JSON. Use post-params instead of a JSON body.
[info] searching keyword pattern: 300123
[info] keyword match:
  89 |                                     <td>$ 530</td>
  90 |                                     <td>$ 53000</td>
  91 |                                     <td>
  92 >                                         <a href="#" class="receipt-link" data-order-id="300123">Receipt</a>
                                                                                                ^~~~~~~           
  93 |                                     </td>
  94 |                                 </tr>
  95 |                                 



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/7_do_http_request_check_archive_listing_300123/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/7_do_http_request_check_archive_listing_300123/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/7_do_http_request_check_archive_listing_300123/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/7_do_http_request_check_archive_listing_300123/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/7_do_http_request_check_archive_listing_300123/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/7_do_http_request_check_archive_listing_300123/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/7_do_http_request_check_archive_listing_300123/manifest.json)
