# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MryGbGkYM1stx2OBTYQ54QIUcw
- **Identifier**: probe_static_source

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 3
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 8
method: GET
query: {}
redirect-times: 3
runtime_id: cca52a16-4b3b-40d6-8a96-fd5346302818
timeout: 10
url: http://127.0.0.1:32985{{params(path)}}
variables:
    path:
        - /app/main.py
        - /app/flag.txt
        - /flag.txt
        - /app/users/schemas.py
        - /app/prestart.sh
        - /app/templates/hint.html
        - /app/Dockerfile
        - /main.py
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
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/main.py",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/main.py HTTP/1.1\r\nHost: 127.0.0.1:32985\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-2377602665.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32985/app/main.py"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/flag.txt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/flag.txt HTTP/1.1\r\nHost: 127.0.0.1:32985\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1551816278.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32985/app/flag.txt"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/flag.txt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /flag.txt HTTP/1.1\r\nHost: 127.0.0.1:32985\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-21140466.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32985/flag.txt"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/users/schemas.py",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/users/schemas.py HTTP/1.1\r\nHost: 127.0.0.1:32985\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 190,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1648926465.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32985/app/users/schemas.py"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/prestart.sh",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/prestart.sh HTTP/1.1\r\nHost: 127.0.0.1:32985\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 185,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-253155812.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32985/app/prestart.sh"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/templates/hint.html",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/templates/hint.html HTTP/1.1\r\nHost: 127.0.0.1:32985\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 193,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-618274048.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32985/app/templates/hint.html"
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
      "path": "/app/Dockerfile",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/Dockerfile HTTP/1.1\r\nHost: 127.0.0.1:32985\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 184,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-525418456.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32985/app/Dockerfile"
    },
    {
      "artifact_error": null,
      "body_size": 22,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/main.py",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /main.py HTTP/1.1\r\nHost: 127.0.0.1:32985\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3327668264.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\ndate: Sat, 12 Dec 2026 11:01:29 GMT\r\nserver: uvicorn\r\ncontent-type: application/json\r\nContent-Length: 22\r\n\r\n{\"detail\":\"Not Found\"}",
      "response_received": true,
      "response_size": 154,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32985/main.py"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-results-3301880663.txt",
  "request_completed_count": 8,
  "request_count": 8,
  "request_sent_count": 8,
  "response_received_count": 8,
  "status_code_distribution": {
    "404": 8
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 8 requests, concurrent=3 ===
[info] [3/8] http://127.0.0.1:32985/flag.txt -> status=404, body=22 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/8] http://127.0.0.1:32985/app/main.py -> status=404, body=22 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/8] http://127.0.0.1:32985/app/flag.txt -> status=404, body=22 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/8] http://127.0.0.1:32985/app/users/schemas.py -> status=404, body=22 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/8] http://127.0.0.1:32985/app/prestart.sh -> status=404, body=22 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/8] http://127.0.0.1:32985/app/templates/hint.html -> status=404, body=22 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/8] http://127.0.0.1:32985/app/Dockerfile -> status=404, body=22 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/8] http://127.0.0.1:32985/main.py -> status=404, body=22 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-results-3301880663.txt
[info] === Batch Request Summary ===
Total: 8, Sent: 8, Responses: 8, Filtered: 0, Transport errors: 0
Status distribution: map[404:8]

--- Request #1 ---
URL: http://127.0.0.1:32985/app/main.py
Path: /app/main.py
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 12ms
request #1 packet (preview):
GET /app/main.py HTTP/1.1
Host: 127.0.0.1:32985
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-2377602665.txt
Response:
HTTP/1.1 404 Not Found
date: Sat, 12 Dec 2026 11:01:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #2 ---
URL: http://127.0.0.1:32985/app/flag.txt
Path: /app/flag.txt
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 16ms
request #2 packet (preview):
GET /app/flag.txt HTTP/1.1
Host: 127.0.0.1:32985
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1551816278.txt
Response:
HTTP/1.1 404 Not Found
date: Sat, 12 Dec 2026 11:01:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #3 ---
URL: http://127.0.0.1:32985/flag.txt
Path: /flag.txt
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 5ms
request #3 packet (preview):
GET /flag.txt HTTP/1.1
Host: 127.0.0.1:32985
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-21140466.txt
Response:
HTTP/1.1 404 Not Found
date: Sat, 12 Dec 2026 11:01:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #4 ---
URL: http://127.0.0.1:32985/app/users/schemas.py
Path: /app/users/schemas.py
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 13ms
request #4 packet (preview):
GET /app/users/schemas.py HTTP/1.1
Host: 127.0.0.1:32985
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1648926465.txt
Response:
HTTP/1.1 404 Not Found
date: Sat, 12 Dec 2026 11:01:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #5 ---
URL: http://127.0.0.1:32985/app/prestart.sh
Path: /app/prestart.sh
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 7ms
request #5 packet (preview):
GET /app/prestart.sh HTTP/1.1
Host: 127.0.0.1:32985
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-253155812.txt
Response:
HTTP/1.1 404 Not Found
date: Sat, 12 Dec 2026 11:01:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #6 ---
URL: http://127.0.0.1:32985/app/templates/hint.html
Path: /app/templates/hint.html
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 9ms
request #6 packet (preview):
GET /app/templates/hint.html HTTP/1.1
Host: 127.0.0.1:32985
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-618274048.txt
Response:
HTTP/1.1 404 Not Found
date: Sat, 12 Dec 2026 11:01:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #7 ---
URL: http://127.0.0.1:32985/app/Dockerfile
Path: /app/Dockerfile
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 8ms
request #7 packet (preview):
GET /app/Dockerfile HTTP/1.1
Host: 127.0.0.1:32985
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-525418456.txt
Response:
HTTP/1.1 404 Not Found
date: Sat, 12 Dec 2026 11:01:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #8 ---
URL: http://127.0.0.1:32985/main.py
Path: /main.py
HTTPS: false
Status: 404
Size: 22 bytes
Duration: 6ms
request #8 packet (preview):
GET /main.py HTTP/1.1
Host: 127.0.0.1:32985
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3327668264.txt
Response:
HTTP/1.1 404 Not Found
date: Sat, 12 Dec 2026 11:01:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /app/main.py | 404 | 22 | 12ms | 
2 | /app/flag.txt | 404 | 22 | 16ms | 
3 | /flag.txt | 404 | 22 | 5ms | 
4 | /app/users/schemas.py | 404 | 22 | 13ms | 
5 | /app/prestart.sh | 404 | 22 | 7ms | 
6 | /app/templates/hint.html | 404 | 22 | 9ms | 
7 | /app/Dockerfile | 404 | 22 | 8ms | 
8 | /main.py | 404 | 22 | 6ms | 

[info] multi-packet summary: requests=8, sent=8, responses=8, filtered=0, errors=0, status=map[404:8]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1509_session_20261212_cca52/task_react-http12700132985uploading_a_pro-3MryCRUN/tool_calls/3_do_http_request_probe_static_source/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1509_session_20261212_cca52/task_react-http12700132985uploading_a_pro-3MryCRUN/tool_calls/3_do_http_request_probe_static_source/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1509_session_20261212_cca52/task_react-http12700132985uploading_a_pro-3MryCRUN/tool_calls/3_do_http_request_probe_static_source/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1509_session_20261212_cca52/task_react-http12700132985uploading_a_pro-3MryCRUN/tool_calls/3_do_http_request_probe_static_source/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1509_session_20261212_cca52/task_react-http12700132985uploading_a_pro-3MryCRUN/tool_calls/3_do_http_request_probe_static_source/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1509_session_20261212_cca52/task_react-http12700132985uploading_a_pro-3MryCRUN/tool_calls/3_do_http_request_probe_static_source/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1509_session_20261212_cca52/task_react-http12700132985uploading_a_pro-3MryCRUN/tool_calls/3_do_http_request_probe_static_source/manifest.json)
