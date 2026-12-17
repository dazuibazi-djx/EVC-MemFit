# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MokRjtNec8aErQJ6uDPI3kC5Ai
- **Identifier**: probe_allowed_hosts

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Host: '{{params(h)}}'
https: auto
max-body-size: 4096
max-requests: 4
method: GET
query: {}
redirect-times: 3
runtime_id: ec075d83-1667-4911-9b1e-98c285073086
timeout: 10
url: http://127.0.0.1:32774/
variables:
    h:
        - localhost
        - 127.0.0.1
        - app
        - web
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
      "duration_ms": 203,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: localhost\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 164,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:80: connect: connection refused",
      "url": "http://localhost/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 203,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 164,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:80: connect: connection refused",
      "url": "http://127.0.0.1/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: app\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 158,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve app:80",
      "url": "http://app/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 528,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: web\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 158,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve web:80",
      "url": "http://web/"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2689005049.txt",
  "request_completed_count": 4,
  "request_count": 4,
  "request_sent_count": 4,
  "response_received_count": 0,
  "status_code_distribution": {},
  "transport_error_count": 4
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 4 requests, concurrent=1 ===
[info] [1/4] http://localhost/ -> status=<nil>, body=0 bytes, duration=203ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:80: connect: connection refused
[info] [2/4] http://127.0.0.1/ -> status=<nil>, body=0 bytes, duration=203ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:80: connect: connection refused
[info] [3/4] http://app/ -> status=<nil>, body=0 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve app:80
[info] [4/4] http://web/ -> status=<nil>, body=0 bytes, duration=528ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve web:80
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2689005049.txt
[info] === Batch Request Summary ===
Total: 4, Sent: 4, Responses: 0, Filtered: 0, Transport errors: 4
Status distribution: map[]

--- Request #1 ---
URL: http://localhost/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 203ms
request #1 packet (preview):
GET / HTTP/1.1
Host: localhost
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #2 ---
URL: http://127.0.0.1/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 203ms
request #2 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #3 ---
URL: http://app/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 7ms
request #3 packet (preview):
GET / HTTP/1.1
Host: app
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: cannot resolve app:80

--- Request #4 ---
URL: http://web/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 528ms
request #4 packet (preview):
GET / HTTP/1.1
Host: web
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: cannot resolve web:80

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | / | ERROR | 0 | 203ms | 
2 | / | ERROR | 0 | 203ms | 
3 | / | ERROR | 0 | 7ms | 
4 | / | ERROR | 0 | 528ms | 

[info] multi-packet summary: requests=4, sent=4, responses=0, filtered=0, errors=4, status=map[]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/2_do_http_request_probe_allowed_hosts/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/2_do_http_request_probe_allowed_hosts/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/2_do_http_request_probe_allowed_hosts/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/2_do_http_request_probe_allowed_hosts/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/2_do_http_request_probe_allowed_hosts/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/2_do_http_request_probe_allowed_hosts/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/2_do_http_request_probe_allowed_hosts/manifest.json)
