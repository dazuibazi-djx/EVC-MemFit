# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-8bc9e8be0de3e6b7658fdeea
- **Identifier**: admin_path_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"
https: auto
max-body-size: 4096
max-requests: 12
method: GET
query: {}
redirect-times: 3
runtime_id: 501bfa98-4a18-4295-b305-7a940b3d73a9
timeout: 10
url: http://127.0.0.1:33051{{params(path)}}
variables:
    path:
        - /admin
        - /admin/jobs
        - /private_jobs
        - /company/1/private_jobs
        - /jobs/private
        - /company/1/jobs/private
        - /flag
        - /admin/flag
        - /company/1
        - /companies
        - /admin/companies
        - /dashboard
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 326,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3924476843.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/admin"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/jobs",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/jobs HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 331,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-160334330.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/admin/jobs"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/private_jobs",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /private_jobs HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 333,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-162564831.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/private_jobs"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 3,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/company/1/private_jobs",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /company/1/private_jobs HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 343,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3890464447.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/company/1/private_jobs"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/jobs/private",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /jobs/private HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 333,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2366544936.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/jobs/private"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/company/1/jobs/private",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /company/1/jobs/private HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 343,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1870796572.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/company/1/jobs/private"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/flag",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /flag HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 325,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2175354478.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/flag"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/flag",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/flag HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 331,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3539262199.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/admin/flag"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/company/1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /company/1 HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 330,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2481754697.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/company/1"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/companies",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /companies HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 330,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1536701425.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/companies"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/companies",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/companies HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 336,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2702182954.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/admin/companies"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33051\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I\"\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 330,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2913242717.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Fri, 04 Dec 2026 06:18:37 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33051/dashboard"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-results-313869974.txt",
  "request_completed_count": 12,
  "request_count": 12,
  "request_sent_count": 12,
  "response_received_count": 12,
  "status_code_distribution": {
    "404": 12
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 12 requests, concurrent=5 ===
[info] [4/12] http://127.0.0.1:33051/company/1/private_jobs -> status=404, body=22 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/12] http://127.0.0.1:33051/admin -> status=404, body=22 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/12] http://127.0.0.1:33051/jobs/private -> status=404, body=22 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/12] http://127.0.0.1:33051/flag -> status=404, body=22 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/12] http://127.0.0.1:33051/admin/jobs -> status=404, body=22 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/12] http://127.0.0.1:33051/private_jobs -> status=404, body=22 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/12] http://127.0.0.1:33051/company/1/jobs/private -> status=404, body=22 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/12] http://127.0.0.1:33051/admin/flag -> status=404, body=22 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/12] http://127.0.0.1:33051/company/1 -> status=404, body=22 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/12] http://127.0.0.1:33051/companies -> status=404, body=22 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/12] http://127.0.0.1:33051/admin/companies -> status=404, body=22 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/12] http://127.0.0.1:33051/dashboard -> status=404, body=22 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-results-313869974.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 0, Transport errors: 0
Status distribution: map[404:12]

--- Request #1 ---
URL: http://127.0.0.1:33051/admin
Path: /admin
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 7ms
request #1 packet (preview):
GET /admin HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3924476843.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #2 ---
URL: http://127.0.0.1:33051/admin/jobs
Path: /admin/jobs
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 18ms
request #2 packet (preview):
GET /admin/jobs HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-160334330.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #3 ---
URL: http://127.0.0.1:33051/private_jobs
Path: /private_jobs
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 21ms
request #3 packet (preview):
GET /private_jobs HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-162564831.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #4 ---
URL: http://127.0.0.1:33051/company/1/private_jobs
Path: /company/1/private_jobs
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 3ms
request #4 packet (preview):
GET /company/1/private_jobs HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3890464447.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #5 ---
URL: http://127.0.0.1:33051/jobs/private
Path: /jobs/private
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 10ms
request #5 packet (preview):
GET /jobs/private HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2366544936.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #6 ---
URL: http://127.0.0.1:33051/company/1/jobs/private
Path: /company/1/jobs/private
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 15ms
request #6 packet (preview):
GET /company/1/jobs/private HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1870796572.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #7 ---
URL: http://127.0.0.1:33051/flag
Path: /flag
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 8ms
request #7 packet (preview):
GET /flag HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2175354478.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #8 ---
URL: http://127.0.0.1:33051/admin/flag
Path: /admin/flag
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 11ms
request #8 packet (preview):
GET /admin/flag HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3539262199.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #9 ---
URL: http://127.0.0.1:33051/company/1
Path: /company/1
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 13ms
request #9 packet (preview):
GET /company/1 HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2481754697.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #10 ---
URL: http://127.0.0.1:33051/companies
Path: /companies
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 16ms
request #10 packet (preview):
GET /companies HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1536701425.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #11 ---
URL: http://127.0.0.1:33051/admin/companies
Path: /admin/companies
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 18ms
request #11 packet (preview):
GET /admin/companies HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2702182954.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #12 ---
URL: http://127.0.0.1:33051/dashboard
Path: /dashboard
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 9ms
request #12 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33051
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MzY2ODkzfQ.6_0xzTqgf0k7doCHXjU9-NeeTw5el98oEkB79xT-k7I"


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2913242717.txt
Response:
HTTP/1.1 404 Not Found
date: Fri, 04 Dec 2026 06:18:37 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /admin | 404 | 22 | 7ms | 
2 | /admin/jobs | 404 | 22 | 18ms | 
3 | /private_jobs | 404 | 22 | 21ms | 
4 | /company/1/private_jobs | 404 | 22 | 3ms | 
5 | /jobs/private | 404 | 22 | 10ms | 
6 | /company/1/jobs/private | 404 | 22 | 15ms | 
7 | /flag | 404 | 22 | 8ms | 
8 | /admin/flag | 404 | 22 | 11ms | 
9 | /company/1 | 404 | 22 | 13ms | 
10 | /companies | 404 | 22 | 16ms | 
11 | /admin/companies | 404 | 22 | 18ms | 
12 | /dashboard | 404 | 22 | 9ms | 

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=0, errors=0, status=map[404:12]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/8_do_http_request_admin_path_probe/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/8_do_http_request_admin_path_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/8_do_http_request_admin_path_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/8_do_http_request_admin_path_probe/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/8_do_http_request_admin_path_probe/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/8_do_http_request_admin_path_probe/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/8_do_http_request_admin_path_probe/manifest.json)
