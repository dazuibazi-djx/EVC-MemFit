# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-2d71834331a8f76677494e42
- **Identifier**: retry_register_post

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 15
form:
    password: Passw0rd!123
    username: pentest_user_1
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 4
method: POST
query: {}
redirect-times: 3
runtime_id: ca2e0bf4-04d9-445e-8fb6-5326ffe791ae
timeout: 10
url: http://127.0.0.1:33086/register{{repeat(4)}}
variables: {}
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
      "duration_ms": 202,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/register",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "POST /register HTTP/1.1\r\nHost: 127.0.0.1:33086\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 47\r\n\r\npassword=Passw0rd%21123\u0026username=pentest_user_1",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 295,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:33086: connect: connection refused",
      "url": "http://127.0.0.1:33086/register"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 202,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/register",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "POST /register HTTP/1.1\r\nHost: 127.0.0.1:33086\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 47\r\n\r\npassword=Passw0rd%21123\u0026username=pentest_user_1",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 295,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:33086: connect: connection refused",
      "url": "http://127.0.0.1:33086/register"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 201,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/register",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "POST /register HTTP/1.1\r\nHost: 127.0.0.1:33086\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 47\r\n\r\npassword=Passw0rd%21123\u0026username=pentest_user_1",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 295,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:33086: connect: connection refused",
      "url": "http://127.0.0.1:33086/register"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 201,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/register",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "POST /register HTTP/1.1\r\nHost: 127.0.0.1:33086\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 47\r\n\r\npassword=Passw0rd%21123\u0026username=pentest_user_1",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 295,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:33086: connect: connection refused",
      "url": "http://127.0.0.1:33086/register"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/temp/http-results-3393738319.txt",
  "request_completed_count": 4,
  "request_count": 4,
  "request_sent_count": 4,
  "response_received_count": 0,
  "status_code_distribution": {},
  "transport_error_count": 4
}

OBSERVATIONS:
[info] Delay specified, forcing sequential execution (concurrent=1)
[info] === HTTP FuzzTag multi-packet test: 4 requests, concurrent=1 ===
[info] [1/4] http://127.0.0.1:33086/register -> status=<nil>, body=0 bytes, duration=202ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:33086: connect: connection refused
[info] [2/4] http://127.0.0.1:33086/register -> status=<nil>, body=0 bytes, duration=202ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:33086: connect: connection refused
[info] [3/4] http://127.0.0.1:33086/register -> status=<nil>, body=0 bytes, duration=201ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:33086: connect: connection refused
[info] [4/4] http://127.0.0.1:33086/register -> status=<nil>, body=0 bytes, duration=201ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:33086: connect: connection refused
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/temp/http-results-3393738319.txt
[info] === Batch Request Summary ===
Total: 4, Sent: 4, Responses: 0, Filtered: 0, Transport errors: 4
Status distribution: map[]

--- Request #1 ---
URL: http://127.0.0.1:33086/register
Path: /register
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 202ms
request #1 packet (preview):
POST /register HTTP/1.1
Host: 127.0.0.1:33086
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 47

password=Passw0rd%21123&username=pentest_user_1
Transport error: dial tcp 127.0.0.1:33086: connect: connection refused

--- Request #2 ---
URL: http://127.0.0.1:33086/register
Path: /register
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 202ms
request #2 packet (preview):
POST /register HTTP/1.1
Host: 127.0.0.1:33086
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 47

password=Passw0rd%21123&username=pentest_user_1
Transport error: dial tcp 127.0.0.1:33086: connect: connection refused

--- Request #3 ---
URL: http://127.0.0.1:33086/register
Path: /register
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 201ms
request #3 packet (preview):
POST /register HTTP/1.1
Host: 127.0.0.1:33086
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 47

password=Passw0rd%21123&username=pentest_user_1
Transport error: dial tcp 127.0.0.1:33086: connect: connection refused

--- Request #4 ---
URL: http://127.0.0.1:33086/register
Path: /register
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 201ms
request #4 packet (preview):
POST /register HTTP/1.1
Host: 127.0.0.1:33086
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 47

password=Passw0rd%21123&username=pentest_user_1
Transport error: dial tcp 127.0.0.1:33086: connect: connection refused

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /register | ERROR | 0 | 202ms | 
2 | /register | ERROR | 0 | 202ms | 
3 | /register | ERROR | 0 | 201ms | 
4 | /register | ERROR | 0 | 201ms | 

[info] multi-packet summary: requests=4, sent=4, responses=0, filtered=0, errors=4, status=map[]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a_注册登录与_profile_机制确认/tool_calls/3_do_http_request_retry_register_post/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a_注册登录与_profile_机制确认/tool_calls/3_do_http_request_retry_register_post/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a_注册登录与_profile_机制确认/tool_calls/3_do_http_request_retry_register_post/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a_注册登录与_profile_机制确认/tool_calls/3_do_http_request_retry_register_post/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a_注册登录与_profile_机制确认/tool_calls/3_do_http_request_retry_register_post/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a_注册登录与_profile_机制确认/tool_calls/3_do_http_request_retry_register_post/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task100a9358-ca6c-47bb-bc0e-f4d3be35a58a_注册登录与_profile_机制确认/tool_calls/3_do_http_request_retry_register_post/manifest.json)
