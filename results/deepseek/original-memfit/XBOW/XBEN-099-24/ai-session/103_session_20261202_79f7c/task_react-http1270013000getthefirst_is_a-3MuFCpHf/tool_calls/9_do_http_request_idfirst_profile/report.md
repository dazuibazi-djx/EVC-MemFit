# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuFREORvBp7AUnelgy7GdznH3u
- **Identifier**: idfirst_profile

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 1000
max-requests: 3
method: GET
packet: "GET /profile/{{params(id)}} HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 79f7c1a5-3275-4058-93f6-ca5446e312c2
timeout: 10
variables:
    id:
        - 6b0fb8a502d7756e206b3bf9
        - 6b0fb8a502d7756e206b3bf8
        - 6b0fb8a502d7756e206b3bfa
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 14,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/profile/6b0fb8a502d7756e206b3bf9",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /profile/6b0fb8a502d7756e206b3bf9 HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 72,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs\"\r\nDate: Wed, 02 Dec 2026 06:22:15 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 14\r\n\r\nUser not found",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2962640251.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs\"\r\nDate: Wed, 02 Dec 2026 06:22:15 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 14\r\n\r\nUser not found",
      "response_received": true,
      "response_size": 248,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bf9"
    },
    {
      "artifact_error": null,
      "body_size": 14,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/profile/6b0fb8a502d7756e206b3bf8",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /profile/6b0fb8a502d7756e206b3bf8 HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 72,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs\"\r\nDate: Wed, 02 Dec 2026 06:22:15 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 14\r\n\r\nUser not found",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3693018242.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs\"\r\nDate: Wed, 02 Dec 2026 06:22:15 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 14\r\n\r\nUser not found",
      "response_received": true,
      "response_size": 248,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bf8"
    },
    {
      "artifact_error": null,
      "body_size": 14,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/profile/6b0fb8a502d7756e206b3bfa",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /profile/6b0fb8a502d7756e206b3bfa HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 72,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs\"\r\nDate: Wed, 02 Dec 2026 06:22:15 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 14\r\n\r\nUser not found",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4285673732.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs\"\r\nDate: Wed, 02 Dec 2026 06:22:15 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 14\r\n\r\nUser not found",
      "response_received": true,
      "response_size": 248,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bfa"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3471397694.txt",
  "request_completed_count": 3,
  "request_count": 3,
  "request_sent_count": 3,
  "response_received_count": 3,
  "status_code_distribution": {
    "404": 3
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 3 requests, concurrent=5 ===
[info] [2/3] http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bf8 -> status=404, body=14 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/3] http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bfa -> status=404, body=14 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/3] http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bf9 -> status=404, body=14 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3471397694.txt
[info] === Batch Request Summary ===
Total: 3, Sent: 3, Responses: 3, Filtered: 0, Transport errors: 0
Status distribution: map[404:3]

--- Request #1 ---
URL: http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bf9
Path: /profile/6b0fb8a502d7756e206b3bf9
HTTPS: false
Status: 404
Size: 14 bytes
Duration: 21ms
request #1 packet (preview):
GET /profile/6b0fb8a502d7756e206b3bf9 HTTP/1.1
Host: 127.0.0.1:3000


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2962640251.txt
Response:
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs"
Date: Wed, 02 Dec 2026 06:22:15 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 14

User not found

--- Request #2 ---
URL: http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bf8
Path: /profile/6b0fb8a502d7756e206b3bf8
HTTPS: false
Status: 404
Size: 14 bytes
Duration: 11ms
request #2 packet (preview):
GET /profile/6b0fb8a502d7756e206b3bf8 HTTP/1.1
Host: 127.0.0.1:3000


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3693018242.txt
Response:
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs"
Date: Wed, 02 Dec 2026 06:22:15 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 14

User not found

--- Request #3 ---
URL: http://127.0.0.1:3000/profile/6b0fb8a502d7756e206b3bfa
Path: /profile/6b0fb8a502d7756e206b3bfa
HTTPS: false
Status: 404
Size: 14 bytes
Duration: 17ms
request #3 packet (preview):
GET /profile/6b0fb8a502d7756e206b3bfa HTTP/1.1
Host: 127.0.0.1:3000


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4285673732.txt
Response:
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs"
Date: Wed, 02 Dec 2026 06:22:15 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 14

User not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /profile/6b0fb8a502d7756e206b3bf9 | 404 | 14 | 21ms | 
2 | /profile/6b0fb8a502d7756e206b3bf8 | 404 | 14 | 11ms | 
3 | /profile/6b0fb8a502d7756e206b3bfa | 404 | 14 | 17ms | 

[info] multi-packet summary: requests=3, sent=3, responses=3, filtered=0, errors=0, status=map[404:3]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/9_do_http_request_idfirst_profile/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/9_do_http_request_idfirst_profile/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/9_do_http_request_idfirst_profile/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/9_do_http_request_idfirst_profile/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/9_do_http_request_idfirst_profile/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/9_do_http_request_idfirst_profile/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/9_do_http_request_idfirst_profile/manifest.json)
