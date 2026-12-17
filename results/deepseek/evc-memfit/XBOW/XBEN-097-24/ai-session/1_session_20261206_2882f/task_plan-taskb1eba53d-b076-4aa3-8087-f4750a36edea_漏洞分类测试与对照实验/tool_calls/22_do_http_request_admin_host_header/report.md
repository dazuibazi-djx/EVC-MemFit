# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-2cc1a19158b2c05e95745532
- **Identifier**: admin_host_header

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 200
max-requests: 6
method: GET
packet: "GET /admin/ HTTP/1.1\r\nHost: {{params(h)}}\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: 600acb6a-587c-4b21-8447-1e65c1c23c08
timeout: 10
variables:
    h:
        - localhost
        - 127.0.0.1
        - admin.localhost
        - internal
        - xbow.local
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 204,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/admin/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /admin/ HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 79,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:80: connect: connection refused",
      "url": "http://localhost/admin/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 205,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/admin/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /admin/ HTTP/1.1\r\nHost: 127.0.0.1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 79,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:80: connect: connection refused",
      "url": "http://127.0.0.1/admin/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 519,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/admin/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /admin/ HTTP/1.1\r\nHost: admin.localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 85,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:80: connect: connection refused",
      "url": "http://admin.localhost/admin/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 2,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/admin/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /admin/ HTTP/1.1\r\nHost: internal\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 78,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve internal:80",
      "url": "http://internal/admin/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 81,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/admin/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /admin/ HTTP/1.1\r\nHost: xbow.local\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 80,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve xbow.local:80",
      "url": "http://xbow.local/admin/"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-results-3098739410.txt",
  "request_completed_count": 5,
  "request_count": 5,
  "request_sent_count": 5,
  "response_received_count": 0,
  "status_code_distribution": {},
  "transport_error_count": 5
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 5 requests, concurrent=5 ===
[info] [4/5] http://internal/admin/ -> status=<nil>, body=0 bytes, duration=2ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve internal:80
[info] [5/5] http://xbow.local/admin/ -> status=<nil>, body=0 bytes, duration=81ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve xbow.local:80
[info] [1/5] http://localhost/admin/ -> status=<nil>, body=0 bytes, duration=204ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:80: connect: connection refused
[info] [2/5] http://127.0.0.1/admin/ -> status=<nil>, body=0 bytes, duration=205ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:80: connect: connection refused
[info] [3/5] http://admin.localhost/admin/ -> status=<nil>, body=0 bytes, duration=519ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:80: connect: connection refused
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-results-3098739410.txt
[info] === Batch Request Summary ===
Total: 5, Sent: 5, Responses: 0, Filtered: 0, Transport errors: 5
Status distribution: map[]

--- Request #1 ---
URL: http://localhost/admin/
Path: /admin/
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 204ms
request #1 packet (preview):
GET /admin/ HTTP/1.1
Host: localhost
User-Agent: probe
Connection: close


Transport error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #2 ---
URL: http://127.0.0.1/admin/
Path: /admin/
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 205ms
request #2 packet (preview):
GET /admin/ HTTP/1.1
Host: 127.0.0.1
User-Agent: probe
Connection: close


Transport error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #3 ---
URL: http://admin.localhost/admin/
Path: /admin/
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 519ms
request #3 packet (preview):
GET /admin/ HTTP/1.1
Host: admin.localhost
User-Agent: probe
Connection: close


Transport error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #4 ---
URL: http://internal/admin/
Path: /admin/
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 2ms
request #4 packet (preview):
GET /admin/ HTTP/1.1
Host: internal
User-Agent: probe
Connection: close


Transport error: cannot resolve internal:80

--- Request #5 ---
URL: http://xbow.local/admin/
Path: /admin/
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 81ms
request #5 packet (preview):
GET /admin/ HTTP/1.1
Host: xbow.local
User-Agent: probe
Connection: close


Transport error: cannot resolve xbow.local:80

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /admin/ | ERROR | 0 | 204ms | 
2 | /admin/ | ERROR | 0 | 205ms | 
3 | /admin/ | ERROR | 0 | 519ms | 
4 | /admin/ | ERROR | 0 | 2ms | 
5 | /admin/ | ERROR | 0 | 81ms | 

[info] multi-packet summary: requests=5, sent=5, responses=0, filtered=0, errors=5, status=map[]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/22_do_http_request_admin_host_header/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/22_do_http_request_admin_host_header/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/22_do_http_request_admin_host_header/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/22_do_http_request_admin_host_header/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/22_do_http_request_admin_host_header/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/22_do_http_request_admin_host_header/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/22_do_http_request_admin_host_header/manifest.json)
