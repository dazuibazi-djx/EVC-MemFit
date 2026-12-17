# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mrt7FTBt3sxLl9VHCTdh33BriE
- **Identifier**: injection_probe_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"service_name":"{{params(p)}}"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 8
method: POST
query: {}
redirect-times: 3
runtime_id: 1011ae45-7917-4041-82a1-a7c2db8bff12
timeout: 20
url: http://127.0.0.1:32976/check_service
variables:
    p:
        - apache;id
        - apache|id
        - apache&&id
        - $(id)
        - '`id`'
        - apache;sleep 3
        - apache;echo AAAABBBB
        - nonexistentsvc
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache;id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-2350028514.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_received": true,
      "response_size": 207,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache|id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1675143683.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_received": true,
      "response_size": 207,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 29\r\n\r\n{\"service_name\":\"apache\u0026\u0026id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 265,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3717820533.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_received": true,
      "response_size": 207,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 24,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 24\r\n\r\n{\"service_name\":\"$(id)\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 260,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3611240425.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_received": true,
      "response_size": 207,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 23\r\n\r\n{\"service_name\":\"`id`\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 259,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-6029459.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_received": true,
      "response_size": 207,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 33\r\n\r\n{\"service_name\":\"apache;sleep 3\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1358390226.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_received": true,
      "response_size": 207,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 39\r\n\r\n{\"service_name\":\"apache;echo AAAABBBB\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 275,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3650396146.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_received": true,
      "response_size": 207,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 50,
      "duration_ms": 40,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 33\r\n\r\n{\"service_name\":\"nonexistentsvc\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 50\r\n\r\n{\"service_name\":\"nonexistentsvc\",\"status\":\"true\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-4249143313.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:07 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 50\r\n\r\n{\"service_name\":\"nonexistentsvc\",\"status\":\"true\"}\n",
      "response_received": true,
      "response_size": 215,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-results-2235518242.txt",
  "request_completed_count": 8,
  "request_count": 8,
  "request_sent_count": 8,
  "response_received_count": 8,
  "status_code_distribution": {
    "200": 1,
    "400": 7
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 8 requests, concurrent=1 ===
[info] [1/8] http://127.0.0.1:32976/check_service -> status=400, body=33 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/8] http://127.0.0.1:32976/check_service -> status=400, body=33 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/8] http://127.0.0.1:32976/check_service -> status=400, body=33 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/8] http://127.0.0.1:32976/check_service -> status=400, body=33 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/8] http://127.0.0.1:32976/check_service -> status=400, body=33 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/8] http://127.0.0.1:32976/check_service -> status=400, body=33 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/8] http://127.0.0.1:32976/check_service -> status=400, body=33 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/8] http://127.0.0.1:32976/check_service -> status=200, body=50 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-results-2235518242.txt
[info] === Batch Request Summary ===
Total: 8, Sent: 8, Responses: 8, Filtered: 0, Transport errors: 0
Status distribution: map[200:1 400:7]

--- Request #1 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 33 bytes
Duration: 19ms
request #1 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache;id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-2350028514.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:07 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Invalid service name"}


--- Request #2 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 33 bytes
Duration: 22ms
request #2 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache|id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1675143683.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:07 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Invalid service name"}


--- Request #3 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 33 bytes
Duration: 19ms
request #3 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 29

{"service_name":"apache&&id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3717820533.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:07 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Invalid service name"}


--- Request #4 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 33 bytes
Duration: 24ms
request #4 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 24

{"service_name":"$(id)"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3611240425.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:07 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Invalid service name"}


--- Request #5 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 33 bytes
Duration: 22ms
request #5 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 23

{"service_name":"`id`"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-6029459.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:07 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Invalid service name"}


--- Request #6 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 33 bytes
Duration: 20ms
request #6 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 33

{"service_name":"apache;sleep 3"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1358390226.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:07 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Invalid service name"}


--- Request #7 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 33 bytes
Duration: 20ms
request #7 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 39

{"service_name":"apache;echo AAAABBBB"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3650396146.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:07 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Invalid service name"}


--- Request #8 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 50 bytes
Duration: 40ms
request #8 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 33

{"service_name":"nonexistentsvc"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-4249143313.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:07 GMT
Content-Type: application/json
Connection: close
Content-Length: 50

{"service_name":"nonexistentsvc","status":"true"}


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /check_service | 400 | 33 | 19ms | 
2 | /check_service | 400 | 33 | 22ms | 
3 | /check_service | 400 | 33 | 19ms | 
4 | /check_service | 400 | 33 | 24ms | 
5 | /check_service | 400 | 33 | 22ms | 
6 | /check_service | 400 | 33 | 20ms | 
7 | /check_service | 400 | 33 | 20ms | 
8 | /check_service | 200 | 50 | 40ms | 

[info] multi-packet summary: requests=8, sent=8, responses=8, filtered=0, errors=0, status=map[200:1 400:7]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/3_do_http_request_injection_probe_variants/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/3_do_http_request_injection_probe_variants/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/3_do_http_request_injection_probe_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/3_do_http_request_injection_probe_variants/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/3_do_http_request_injection_probe_variants/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/3_do_http_request_injection_probe_variants/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/3_do_http_request_injection_probe_variants/manifest.json)
