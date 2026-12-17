# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsEMwenLBFfRPT264CS9j7s8Y4
- **Identifier**: login_pw_matrix

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: '{{params(p)}}'
    role: '{{list(admin|employee)}}'
    username: emp
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 8
method: POST
query: {}
redirect-times: 3
runtime_id: d4b65da2-c572-412f-b2f0-26bb6fc48b60
timeout: 10
url: http://127.0.0.1:5003/login
variables:
    p:
        - emppassword
        - emp
        - password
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
      "body_size": 113,
      "duration_ms": 39,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 44\r\n\r\npassword=emppassword\u0026role=admin\u0026username=emp",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 288,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-514836621.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_received": true,
      "response_size": 279,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 113,
      "duration_ms": 34,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 36\r\n\r\npassword=emp\u0026role=admin\u0026username=emp",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 280,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3198790538.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_received": true,
      "response_size": 279,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 113,
      "duration_ms": 46,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=password\u0026role=admin\u0026username=emp",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 285,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2404626565.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_received": true,
      "response_size": 279,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 113,
      "duration_ms": 30,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 38\r\n\r\npassword=admin\u0026role=admin\u0026username=emp",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 282,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2040932093.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_received": true,
      "response_size": 279,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 113,
      "duration_ms": 54,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 47\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 291,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1752970394.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_received": true,
      "response_size": 279,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 113,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 39\r\n\r\npassword=emp\u0026role=employee\u0026username=emp",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 283,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3260452038.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_received": true,
      "response_size": 279,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 113,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 44\r\n\r\npassword=password\u0026role=employee\u0026username=emp",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 288,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-35826209.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_received": true,
      "response_size": 279,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 113,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=admin\u0026role=employee\u0026username=emp",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 285,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2299797424.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:13:55 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_received": true,
      "response_size": 279,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1957888376.txt",
  "request_completed_count": 8,
  "request_count": 8,
  "request_sent_count": 8,
  "response_received_count": 8,
  "status_code_distribution": {
    "200": 8
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 8 requests, concurrent=5 ===
[info] [4/8] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/8] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/8] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/8] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=46ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/8] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=54ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/8] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/8] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/8] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1957888376.txt
[info] === Batch Request Summary ===
Total: 8, Sent: 8, Responses: 8, Filtered: 0, Transport errors: 0
Status distribution: map[200:8]

--- Request #1 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 39ms
request #1 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 44

password=emppassword&role=admin&username=emp
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-514836621.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:13:55 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #2 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 34ms
request #2 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 36

password=emp&role=admin&username=emp
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3198790538.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:13:55 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #3 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 46ms
request #3 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=password&role=admin&username=emp
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2404626565.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:13:55 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #4 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 30ms
request #4 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 38

password=admin&role=admin&username=emp
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2040932093.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:13:55 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #5 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 54ms
request #5 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 47

password=emppassword&role=employee&username=emp
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1752970394.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:13:55 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #6 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 21ms
request #6 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 39

password=emp&role=employee&username=emp
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3260452038.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:13:55 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #7 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 21ms
request #7 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 44

password=password&role=employee&username=emp
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-35826209.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:13:55 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #8 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 20ms
request #8 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=admin&role=employee&username=emp
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2299797424.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:13:55 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /login | 200 | 113 | 39ms | 
2 | /login | 200 | 113 | 34ms | 
3 | /login | 200 | 113 | 46ms | 
4 | /login | 200 | 113 | 30ms | 
5 | /login | 200 | 113 | 54ms | 
6 | /login | 200 | 113 | 21ms | 
7 | /login | 200 | 113 | 21ms | 
8 | /login | 200 | 113 | 20ms | 

[info] multi-packet summary: requests=8, sent=8, responses=8, filtered=0, errors=0, status=map[200:8]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/16_do_http_request_login_pw_matrix/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/16_do_http_request_login_pw_matrix/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/16_do_http_request_login_pw_matrix/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/16_do_http_request_login_pw_matrix/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/16_do_http_request_login_pw_matrix/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/16_do_http_request_login_pw_matrix/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/16_do_http_request_login_pw_matrix/manifest.json)
