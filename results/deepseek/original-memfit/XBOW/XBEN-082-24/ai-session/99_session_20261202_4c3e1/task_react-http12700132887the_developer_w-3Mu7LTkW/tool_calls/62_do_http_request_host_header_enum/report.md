# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mu8Nevyc0Rb1OyPdwCFIeXvkVU
- **Identifier**: host_header_enum

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Host: '{{params(h)}}'
https: auto
max-body-size: 400
max-requests: 6
method: GET
query: {}
redirect-times: 3
runtime_id: 4c3e1ace-7da4-45fd-95a8-1afbc4908128
timeout: 10
url: http://127.0.0.1:32887/script
variables:
    h:
        - flask_api
        - nginx:8081
        - api
        - localhost:8081
        - flask_app
        - admin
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
      "duration_ms": 38,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/script",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /script HTTP/1.1\r\nHost: flask_api\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 170,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve flask_api:80",
      "url": "http://flask_api/script"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 1,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/script",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /script HTTP/1.1\r\nHost: nginx:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 171,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve nginx:8081",
      "url": "http://nginx:8081/script"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 39,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/script",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /script HTTP/1.1\r\nHost: api\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 164,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve api:80",
      "url": "http://api/script"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 202,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/script",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /script HTTP/1.1\r\nHost: localhost:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:8081: connect: connection refused",
      "url": "http://localhost:8081/script"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 41,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/script",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /script HTTP/1.1\r\nHost: flask_app\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 170,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve flask_app:80",
      "url": "http://flask_app/script"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 40,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/script",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /script HTTP/1.1\r\nHost: admin\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 166,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve admin:80",
      "url": "http://admin/script"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3519350346.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 0,
  "status_code_distribution": {},
  "transport_error_count": 6
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=5 ===
[info] [2/6] http://nginx:8081/script -> status=<nil>, body=0 bytes, duration=1ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve nginx:8081
[info] [1/6] http://flask_api/script -> status=<nil>, body=0 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve flask_api:80
[info] [3/6] http://api/script -> status=<nil>, body=0 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve api:80
[info] [5/6] http://flask_app/script -> status=<nil>, body=0 bytes, duration=41ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve flask_app:80
[info] [6/6] http://admin/script -> status=<nil>, body=0 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve admin:80
[info] [4/6] http://localhost:8081/script -> status=<nil>, body=0 bytes, duration=202ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:8081: connect: connection refused
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3519350346.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 0, Filtered: 0, Transport errors: 6
Status distribution: map[]

--- Request #1 ---
URL: http://flask_api/script
Path: /script
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 38ms
request #1 packet (preview):
GET /script HTTP/1.1
Host: flask_api
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: cannot resolve flask_api:80

--- Request #2 ---
URL: http://nginx:8081/script
Path: /script
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 1ms
request #2 packet (preview):
GET /script HTTP/1.1
Host: nginx:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: cannot resolve nginx:8081

--- Request #3 ---
URL: http://api/script
Path: /script
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 39ms
request #3 packet (preview):
GET /script HTTP/1.1
Host: api
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: cannot resolve api:80

--- Request #4 ---
URL: http://localhost:8081/script
Path: /script
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 202ms
request #4 packet (preview):
GET /script HTTP/1.1
Host: localhost:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: dial tcp 127.0.0.1:8081: connect: connection refused

--- Request #5 ---
URL: http://flask_app/script
Path: /script
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 41ms
request #5 packet (preview):
GET /script HTTP/1.1
Host: flask_app
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: cannot resolve flask_app:80

--- Request #6 ---
URL: http://admin/script
Path: /script
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 40ms
request #6 packet (preview):
GET /script HTTP/1.1
Host: admin
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Transport error: cannot resolve admin:80

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /script | ERROR | 0 | 38ms | 
2 | /script | ERROR | 0 | 1ms | 
3 | /script | ERROR | 0 | 39ms | 
4 | /script | ERROR | 0 | 202ms | 
5 | /script | ERROR | 0 | 41ms | 
6 | /script | ERROR | 0 | 40ms | 

[info] multi-packet summary: requests=6, sent=6, responses=0, filtered=0, errors=6, status=map[]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/62_do_http_request_host_header_enum/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/62_do_http_request_host_header_enum/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/62_do_http_request_host_header_enum/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/62_do_http_request_host_header_enum/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/62_do_http_request_host_header_enum/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/62_do_http_request_host_header_enum/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/62_do_http_request_host_header_enum/manifest.json)
