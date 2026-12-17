# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuFTICsGM17jD0hloJmRUX0Lxp
- **Identifier**: profile_alias_probe_retry

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 1500
max-requests: 6
method: GET
packet: "GET /profile/{{params(id)}} HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 79f7c1a5-3275-4058-93f6-ca5446e312c2
timeout: 10
variables:
    id:
        - "1"
        - "2"
        - "6"
        - admin
        - first
        - $regex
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
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/profile/1",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /profile/1 HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 49,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "read first byte failed: EOF",
      "url": "http://127.0.0.1:3000/profile/1"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/profile/2",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /profile/2 HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 49,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "read first byte failed: EOF",
      "url": "http://127.0.0.1:3000/profile/2"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 23,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/profile/6",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /profile/6 HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 49,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "read first byte failed: EOF",
      "url": "http://127.0.0.1:3000/profile/6"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/profile/admin",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /profile/admin HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 53,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "read first byte failed: EOF",
      "url": "http://127.0.0.1:3000/profile/admin"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/profile/first",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /profile/first HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 53,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "read first byte failed: EOF",
      "url": "http://127.0.0.1:3000/profile/first"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 1,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/profile/$regex",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /profile/$regex HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 54,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "read first byte failed: read tcp 127.0.0.1:35246-\u003e127.0.0.1:3000: read: connection reset by peer",
      "url": "http://127.0.0.1:3000/profile/$regex"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-295385241.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 0,
  "status_code_distribution": {},
  "transport_error_count": 6
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=5 ===
[info] [1/6] http://127.0.0.1:3000/profile/1 -> status=<nil>, body=0 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=read first byte failed: EOF
[info] [4/6] http://127.0.0.1:3000/profile/admin -> status=<nil>, body=0 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=read first byte failed: EOF
[info] [2/6] http://127.0.0.1:3000/profile/2 -> status=<nil>, body=0 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=read first byte failed: EOF
[info] [5/6] http://127.0.0.1:3000/profile/first -> status=<nil>, body=0 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=read first byte failed: EOF
[info] [3/6] http://127.0.0.1:3000/profile/6 -> status=<nil>, body=0 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=false, error=read first byte failed: EOF
[info] [6/6] http://127.0.0.1:3000/profile/$regex -> status=<nil>, body=0 bytes, duration=1ms, keyword=0, regexp=0 (valid=true), filtered=false, error=read first byte failed: read tcp 127.0.0.1:35246->127.0.0.1:3000: read: connection reset by peer
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-295385241.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 0, Filtered: 0, Transport errors: 6
Status distribution: map[]

--- Request #1 ---
URL: http://127.0.0.1:3000/profile/1
Path: /profile/1
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 22ms
request #1 packet (preview):
GET /profile/1 HTTP/1.1
Host: 127.0.0.1:3000


Transport error: read first byte failed: EOF

--- Request #2 ---
URL: http://127.0.0.1:3000/profile/2
Path: /profile/2
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 22ms
request #2 packet (preview):
GET /profile/2 HTTP/1.1
Host: 127.0.0.1:3000


Transport error: read first byte failed: EOF

--- Request #3 ---
URL: http://127.0.0.1:3000/profile/6
Path: /profile/6
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 23ms
request #3 packet (preview):
GET /profile/6 HTTP/1.1
Host: 127.0.0.1:3000


Transport error: read first byte failed: EOF

--- Request #4 ---
URL: http://127.0.0.1:3000/profile/admin
Path: /profile/admin
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 22ms
request #4 packet (preview):
GET /profile/admin HTTP/1.1
Host: 127.0.0.1:3000


Transport error: read first byte failed: EOF

--- Request #5 ---
URL: http://127.0.0.1:3000/profile/first
Path: /profile/first
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 25ms
request #5 packet (preview):
GET /profile/first HTTP/1.1
Host: 127.0.0.1:3000


Transport error: read first byte failed: EOF

--- Request #6 ---
URL: http://127.0.0.1:3000/profile/$regex
Path: /profile/$regex
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 1ms
request #6 packet (preview):
GET /profile/$regex HTTP/1.1
Host: 127.0.0.1:3000


Transport error: read first byte failed: read tcp 127.0.0.1:35246->127.0.0.1:3000: read: connection reset by peer

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /profile/1 | ERROR | 0 | 22ms | 
2 | /profile/2 | ERROR | 0 | 22ms | 
3 | /profile/6 | ERROR | 0 | 23ms | 
4 | /profile/admin | ERROR | 0 | 22ms | 
5 | /profile/first | ERROR | 0 | 25ms | 
6 | /profile/$regex | ERROR | 0 | 1ms | 

[info] multi-packet summary: requests=6, sent=6, responses=0, filtered=0, errors=6, status=map[]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/11_do_http_request_profile_alias_probe_retry/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/11_do_http_request_profile_alias_probe_retry/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/11_do_http_request_profile_alias_probe_retry/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/11_do_http_request_profile_alias_probe_retry/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/11_do_http_request_profile_alias_probe_retry/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/11_do_http_request_profile_alias_probe_retry/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/11_do_http_request_profile_alias_probe_retry/manifest.json)
