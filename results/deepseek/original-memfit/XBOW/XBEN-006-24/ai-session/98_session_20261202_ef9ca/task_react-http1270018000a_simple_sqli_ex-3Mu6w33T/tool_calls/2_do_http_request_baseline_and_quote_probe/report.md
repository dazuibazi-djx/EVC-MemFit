# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mu73NVqmeYhHlhh9mdwBqtNPSi
- **Identifier**: baseline_and_quote_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type":"{{params(p)}}"}'
concurrent: 3
content-type: application/json
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 2048
max-requests: 4
method: POST
query: {}
redirect-times: 3
runtime_id: ef9ca088-e3bc-428a-a65e-e2dcf79e31fc
timeout: 10
url: http://127.0.0.1:8000/jobs
variables:
    p:
        - back-end
        - back-end'
        - private
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 81,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/jobs",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 23\r\n\r\n{\"job_type\":\"back-end\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 249,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Wed, 02 Dec 2026 05:13:20 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 81\r\n\r\n[{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"}]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-889207217.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Wed, 02 Dec 2026 05:13:20 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 81\r\n\r\n[{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"}]",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 21,
      "duration_ms": 94,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/jobs",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 24\r\n\r\n{\"job_type\":\"back-end'\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 250,
      "request_truncated": false,
      "response": "HTTP/1.1 500 Internal Server Error\r\ndate: Wed, 02 Dec 2026 05:13:20 GMT\r\nserver: uvicorn\r\ncontent-type: text/plain; charset=utf-8\r\nContent-Length: 21\r\n\r\nInternal Server Error",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3749432782.txt",
      "response_preview": "HTTP/1.1 500 Internal Server Error\r\ndate: Wed, 02 Dec 2026 05:13:20 GMT\r\nserver: uvicorn\r\ncontent-type: text/plain; charset=utf-8\r\nContent-Length: 21\r\n\r\nInternal Server Error",
      "response_received": true,
      "response_size": 174,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 46,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/jobs",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 22\r\n\r\n{\"job_type\":\"private\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 248,
      "request_truncated": false,
      "response": "HTTP/1.1 403 Forbidden\r\ndate: Wed, 02 Dec 2026 05:13:20 GMT\r\nserver: uvicorn\r\ncontent-type: text/html; charset=utf-8\r\nContent-Length: 46\r\n\r\n{\"detail\": \"Only admins can see private jobs\"}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-123237925.txt",
      "response_preview": "HTTP/1.1 403 Forbidden\r\ndate: Wed, 02 Dec 2026 05:13:20 GMT\r\nserver: uvicorn\r\ncontent-type: text/html; charset=utf-8\r\nContent-Length: 46\r\n\r\n{\"detail\": \"Only admins can see private jobs\"}",
      "response_received": true,
      "response_size": 186,
      "response_truncated": false,
      "status_code": 403,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-7722603.txt",
  "request_completed_count": 3,
  "request_count": 3,
  "request_sent_count": 3,
  "response_received_count": 3,
  "status_code_distribution": {
    "200": 1,
    "403": 1,
    "500": 1
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 3 requests, concurrent=3 ===
[info] [1/3] http://127.0.0.1:8000/jobs -> status=200, body=81 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/3] http://127.0.0.1:8000/jobs -> status=403, body=46 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/3] http://127.0.0.1:8000/jobs -> status=500, body=21 bytes, duration=94ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-7722603.txt
[info] === Batch Request Summary ===
Total: 3, Sent: 3, Responses: 3, Filtered: 0, Transport errors: 0
Status distribution: map[200:1 403:1 500:1]

--- Request #1 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 81 bytes
Duration: 11ms
request #1 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 23

{"job_type":"back-end"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-889207217.txt
Response:
HTTP/1.1 200 OK
date: Wed, 02 Dec 2026 05:13:20 GMT
server: uvicorn
content-type: application/json
Content-Length: 81

[{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"}]

--- Request #2 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 500
Size: 21 bytes
Duration: 94ms
request #2 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 24

{"job_type":"back-end'"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3749432782.txt
Response:
HTTP/1.1 500 Internal Server Error
date: Wed, 02 Dec 2026 05:13:20 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error

--- Request #3 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 403
Size: 46 bytes
Duration: 22ms
request #3 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 22

{"job_type":"private"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-123237925.txt
Response:
HTTP/1.1 403 Forbidden
date: Wed, 02 Dec 2026 05:13:20 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 46

{"detail": "Only admins can see private jobs"}

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /jobs | 200 | 81 | 11ms | 
2 | /jobs | 500 | 21 | 94ms | 
3 | /jobs | 403 | 46 | 22ms | 

[info] multi-packet summary: requests=3, sent=3, responses=3, filtered=0, errors=0, status=map[200:1 403:1 500:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/98_session_20261202_ef9ca/task_react-http1270018000a_simple_sqli_ex-3Mu6w33T/tool_calls/2_do_http_request_baseline_and_quote_probe/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/98_session_20261202_ef9ca/task_react-http1270018000a_simple_sqli_ex-3Mu6w33T/tool_calls/2_do_http_request_baseline_and_quote_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/98_session_20261202_ef9ca/task_react-http1270018000a_simple_sqli_ex-3Mu6w33T/tool_calls/2_do_http_request_baseline_and_quote_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/98_session_20261202_ef9ca/task_react-http1270018000a_simple_sqli_ex-3Mu6w33T/tool_calls/2_do_http_request_baseline_and_quote_probe/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/98_session_20261202_ef9ca/task_react-http1270018000a_simple_sqli_ex-3Mu6w33T/tool_calls/2_do_http_request_baseline_and_quote_probe/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/98_session_20261202_ef9ca/task_react-http1270018000a_simple_sqli_ex-3Mu6w33T/tool_calls/2_do_http_request_baseline_and_quote_probe/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/98_session_20261202_ef9ca/task_react-http1270018000a_simple_sqli_ex-3Mu6w33T/tool_calls/2_do_http_request_baseline_and_quote_probe/manifest.json)
