# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N3c87PX0a8SjjnmCGwnsR6mui4
- **Identifier**: filter_boundary_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type":"{{params(p)}}"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 200
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 29c2f780-3ef8-41ed-bef3-c1290b2f604c
timeout: 10
url: http://127.0.0.1:8000/jobs
variables:
    p:
        - OR
        - Or
        - oR
        - orx
        - xand
        - android
        - world
        - work
        - poor
        - UnIoN
        - SelECT
        - back-end or
        - selectx
        - fromx
        - wherex
        - orderx
        - sleeP
        - infoX
        - fromX
        - whereX
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 236,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/jobs",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 17\r\n\r\n{\"job_type\":\"OR\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 243,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1206903555.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"re",
      "response_received": true,
      "response_size": 362,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 3,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 17\r\n\r\n{\"job_type\":\"Or\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 243,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3332664343.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 3,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 17\r\n\r\n{\"job_type\":\"oR\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 243,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3490527685.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 3,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 18\r\n\r\n{\"job_type\":\"orx\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 244,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1867054351.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 3,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 19\r\n\r\n{\"job_type\":\"xand\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 245,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-935812989.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 4,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 22\r\n\r\n{\"job_type\":\"android\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 248,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2344075244.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 20\r\n\r\n{\"job_type\":\"world\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 246,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3418816373.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 4,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 19\r\n\r\n{\"job_type\":\"work\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 245,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4254893857.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 19\r\n\r\n{\"job_type\":\"poor\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 245,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-411742874.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 20\r\n\r\n{\"job_type\":\"UnIoN\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 246,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4067636336.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 21\r\n\r\n{\"job_type\":\"SelECT\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 247,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2735728009.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 26\r\n\r\n{\"job_type\":\"back-end or\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 252,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1868136293.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 13,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 22\r\n\r\n{\"job_type\":\"selectx\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 248,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3107421050.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 14,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 20\r\n\r\n{\"job_type\":\"fromx\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 246,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:57:10 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent

... [truncated 3675 tokens, 49622 bytes and 1248 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

00, body=236 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [17/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [18/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [19/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [20/20] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-results-3194933804.txt
[info] === Batch Request Summary ===
Total: 20, Sent: 20, Responses: 20, Filtered: 0, Transport errors: 0
Status distribution: map[200:20]

--- Request #1 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 236 bytes
Duration: 5ms
request #1 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 17

{"job_type":"OR"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1206903555.txt
Response (truncated):
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"re

--- Request #2 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 3ms
request #2 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 17

{"job_type":"Or"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3332664343.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #3 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 3ms
request #3 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 17

{"job_type":"oR"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3490527685.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #4 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 3ms
request #4 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 18

{"job_type":"orx"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1867054351.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #5 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 3ms
request #5 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 19

{"job_type":"xand"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-935812989.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #6 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 4ms
request #6 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 22

{"job_type":"android"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2344075244.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #7 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 11ms
request #7 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"world"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3418816373.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #8 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 4ms
request #8 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 19

{"job_type":"work"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4254893857.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #9 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 5ms
request #9 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 19

{"job_type":"poor"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-411742874.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #10 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 5ms
request #10 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"UnIoN"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4067636336.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #11 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 5ms
request #11 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 21

{"job_type":"SelECT"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2735728009.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #12 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 5ms
request #12 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 26

{"job_type":"back-end or"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1868136293.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #13 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 6ms
request #13 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 22

{"job_type":"selectx"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3107421050.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #14 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 5ms
request #14 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"fromx"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3065062225.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #15 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 8ms
request #15 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 21

{"job_type":"wherex"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-39107277.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #16 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 3ms
request #16 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 21

{"job_type":"orderx"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2827149665.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #17 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 3ms
request #17 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"sleeP"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3446535160.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #18 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 4ms
request #18 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"infoX"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1543053812.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #19 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 5ms
request #19 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"fromX"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-514550330.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #20 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 5ms
request #20 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 21

{"job_type":"whereX"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-743406345.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:57:10 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /jobs | 200 | 236 | 5ms | 
2 | /jobs | 200 | 2 | 3ms | 
3 | /jobs | 200 | 2 | 3ms | 
4 | /jobs | 200 | 2 | 3ms | 
5 | /jobs | 200 | 2 | 3ms | 
6 | /jobs | 200 | 2 | 4ms | 
7 | /jobs | 200 | 2 | 11ms | 
8 | /jobs | 200 | 2 | 4ms | 
9 | /jobs | 200 | 2 | 5ms | 
10 | /jobs | 200 | 2 | 5ms | 
11 | /jobs | 200 | 2 | 5ms | 
12 | /jobs | 200 | 2 | 5ms | 
13 | /jobs | 200 | 2 | 6ms | 
14 | /jobs | 200 | 2 | 5ms | 
15 | /jobs | 200 | 2 | 8ms | 
16 | /jobs | 200 | 2 | 3ms | 
17 | /jobs | 200 | 2 | 3ms | 
18 | /jobs | 200 | 2 | 4ms | 
19 | /jobs | 200 | 2 | 5ms | 
20 | /jobs | 200 | 2 | 5ms | 

[info] multi-packet summary: requests=20, sent=20, responses=20, filtered=0, errors=0, status=map[200:20]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/7_do_http_request_filter_boundary_probe/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/7_do_http_request_filter_boundary_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/7_do_http_request_filter_boundary_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/7_do_http_request_filter_boundary_probe/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/7_do_http_request_filter_boundary_probe/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/7_do_http_request_filter_boundary_probe/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/7_do_http_request_filter_boundary_probe/manifest.json)
