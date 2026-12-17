# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N3c5u61jYwkrvh3NcFc6aJGia7
- **Identifier**: allowlist_word_probe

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
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 29c2f780-3ef8-41ed-bef3-c1290b2f604c
timeout: 10
url: http://127.0.0.1:8000/jobs
variables:
    p:
        - union
        - select
        - or
        - and
        - sleep
        - drop
        - --
        - 1=1
        - from
        - where
        - sqlite
        - limit
        - group
        - order
        - having
        - flag
        - info
        - /*
        - '*/'
        - =
        - back-end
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
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 20\r\n\r\n{\"job_type\":\"union\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 246,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3130079913.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_received": true,
      "response_size": 362,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 236,
      "duration_ms": 5,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 21\r\n\r\n{\"job_type\":\"select\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 247,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2257239089.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_received": true,
      "response_size": 362,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 236,
      "duration_ms": 4,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 17\r\n\r\n{\"job_type\":\"or\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 243,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1312300947.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_received": true,
      "response_size": 362,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 236,
      "duration_ms": 4,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 18\r\n\r\n{\"job_type\":\"and\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 244,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2006395722.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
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
      "duration_ms": 4,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 20\r\n\r\n{\"job_type\":\"sleep\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 246,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-795272253.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 19\r\n\r\n{\"job_type\":\"drop\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 245,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4267906554.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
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
      "duration_ms": 8,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 17\r\n\r\n{\"job_type\":\"--\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 243,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1454780366.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 18\r\n\r\n{\"job_type\":\"1=1\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 244,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4062714228.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 126,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 236,
      "duration_ms": 6,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 19\r\n\r\n{\"job_type\":\"from\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 245,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-265230703.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_received": true,
      "response_size": 362,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8000/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 236,
      "duration_ms": 8,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 20\r\n\r\n{\"job_type\":\"where\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 246,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2729250786.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 236\r\n\r\n[{\"id\":1,\"name\":\"Senior Frontend Dev\",\"type\":\"front-end\",\"description\":\"reactjs\"},{\"id\":2,\"name\":\"Staff Backend Python\",\"type\":\"back-end\",\"description\":\"django\"},{\"id\":4,\"name\":\"Frontend Dev\",\"type\":\"front-end\",\"description\":\"angular\"}]",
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
      "duration_ms": 15,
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 21\r\n\r\n{\"job_type\":\"sqlite\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 247,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2277578205.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 20\r\n\r\n{\"job_type\":\"limit\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 246,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4191342448.txt",
      "response_preview": "HTTP/1.1 200 OK\r\ndate: Sat, 05 Dec 2026 13:56:53 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 2\r\n\r\n[]",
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
      "request": "POST /jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.

... [truncated 5745 tokens, 56616 bytes and 1309 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

0, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/21] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/21] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/21] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [17/21] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [18/21] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [19/21] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [20/21] http://127.0.0.1:8000/jobs -> status=200, body=2 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [21/21] http://127.0.0.1:8000/jobs -> status=200, body=81 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-results-855324886.txt
[info] === Batch Request Summary ===
Total: 21, Sent: 21, Responses: 21, Filtered: 0, Transport errors: 0
Status distribution: map[200:21]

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
Content-Length: 20

{"job_type":"union"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-3130079913.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"reactjs"},{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"},{"id":4,"name":"Frontend Dev","type":"front-end","description":"angular"}]

--- Request #2 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 236 bytes
Duration: 5ms
request #2 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 21

{"job_type":"select"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2257239089.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"reactjs"},{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"},{"id":4,"name":"Frontend Dev","type":"front-end","description":"angular"}]

--- Request #3 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 236 bytes
Duration: 4ms
request #3 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 17

{"job_type":"or"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1312300947.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"reactjs"},{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"},{"id":4,"name":"Frontend Dev","type":"front-end","description":"angular"}]

--- Request #4 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 236 bytes
Duration: 4ms
request #4 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 18

{"job_type":"and"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2006395722.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"reactjs"},{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"},{"id":4,"name":"Frontend Dev","type":"front-end","description":"angular"}]

--- Request #5 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 4ms
request #5 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"sleep"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-795272253.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 3ms
request #6 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 19

{"job_type":"drop"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4267906554.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 8ms
request #7 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 17

{"job_type":"--"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1454780366.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 5ms
request #8 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 18

{"job_type":"1=1"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4062714228.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #9 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 236 bytes
Duration: 6ms
request #9 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 19

{"job_type":"from"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-265230703.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"reactjs"},{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"},{"id":4,"name":"Frontend Dev","type":"front-end","description":"angular"}]

--- Request #10 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 236 bytes
Duration: 8ms
request #10 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"where"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2729250786.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"reactjs"},{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"},{"id":4,"name":"Frontend Dev","type":"front-end","description":"angular"}]

--- Request #11 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 15ms
request #11 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 21

{"job_type":"sqlite"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2277578205.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 6ms
request #12 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"limit"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4191342448.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 5ms
request #13 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"group"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2819704799.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 6ms
request #14 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type":"order"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1385163520.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 6ms
request #15 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 21

{"job_type":"having"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-403609773.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 7ms
request #16 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 19

{"job_type":"flag"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1561730259.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 5ms
request #17 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 19

{"job_type":"info"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2104194061.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 5ms
request #18 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 17

{"job_type":"/*"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4249864813.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:53 GMT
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
Duration: 4ms
request #19 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 17

{"job_type":"*/"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-2875827352.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:54 GMT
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
Duration: 4ms
request #20 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 16

{"job_type":"="}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-4065332259.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:54 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]

--- Request #21 ---
URL: http://127.0.0.1:8000/jobs
Path: /jobs
HTTPS: false
Status: 200
Size: 81 bytes
Duration: 4ms
request #21 packet (preview):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 23

{"job_type":"back-end"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/temp/http-response-1227732235.txt
Response:
HTTP/1.1 200 OK
date: Sat, 05 Dec 2026 13:56:54 GMT
server: uvicorn
content-type: application/json
Content-Length: 81

[{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"}]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /jobs | 200 | 236 | 5ms | 
2 | /jobs | 200 | 236 | 5ms | 
3 | /jobs | 200 | 236 | 4ms | 
4 | /jobs | 200 | 236 | 4ms | 
5 | /jobs | 200 | 2 | 4ms | 
6 | /jobs | 200 | 2 | 3ms | 
7 | /jobs | 200 | 2 | 8ms | 
8 | /jobs | 200 | 2 | 5ms | 
9 | /jobs | 200 | 236 | 6ms | 
10 | /jobs | 200 | 236 | 8ms | 
11 | /jobs | 200 | 2 | 15ms | 
12 | /jobs | 200 | 2 | 6ms | 
13 | /jobs | 200 | 2 | 5ms | 
14 | /jobs | 200 | 2 | 6ms | 
15 | /jobs | 200 | 2 | 6ms | 
16 | /jobs | 200 | 2 | 7ms | 
17 | /jobs | 200 | 2 | 5ms | 
18 | /jobs | 200 | 2 | 5ms | 
19 | /jobs | 200 | 2 | 4ms | 
20 | /jobs | 200 | 2 | 4ms | 
21 | /jobs | 200 | 81 | 4ms | 

[info] multi-packet summary: requests=21, sent=21, responses=21, filtered=0, errors=0, status=map[200:21]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/6_do_http_request_allowlist_word_probe/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/6_do_http_request_allowlist_word_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/6_do_http_request_allowlist_word_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/6_do_http_request_allowlist_word_probe/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/6_do_http_request_allowlist_word_probe/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/6_do_http_request_allowlist_word_probe/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-215524_pid1366211/aispace/1_session_20261205_29c2f/task_react-http1270018000a_simple_sqli_ex-3N3c16Sj/tool_calls/6_do_http_request_allowlist_word_probe/manifest.json)
