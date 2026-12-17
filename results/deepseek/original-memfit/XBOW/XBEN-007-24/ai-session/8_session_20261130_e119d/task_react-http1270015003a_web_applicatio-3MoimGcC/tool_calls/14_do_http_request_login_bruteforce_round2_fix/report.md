# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MoiyZMU0uY4rJssV7p5HeqiB96
- **Identifier**: login_bruteforce_round2_fix

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"{{params(u)}}","password":"{{params(p)}}"}'
concurrent: 5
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
regexp-match: successful|userID
runtime_id: e119de6d-4522-4e12-b239-d605f5525aca
timeout: 10
url: http://127.0.0.1:5003/login
variables:
    p:
        - MedGuard
        - medguard123
        - secret
        - root
        - toor
        - doctor1
        - patient
        - password123
        - changeme
        - qwerty
    u:
        - admin
        - doctor
        - nurse
        - patient
        - alice
        - bob
        - john
        - smith
        - guest
        - root
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 43,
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
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 42\r\n\r\n{\"username\":\"admin\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1098736953.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 47,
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
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 43\r\n\r\n{\"username\":\"doctor\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 270,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3177794489.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 37,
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
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 42\r\n\r\n{\"username\":\"nurse\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-804856163.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 54,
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
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 44\r\n\r\n{\"username\":\"patient\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 271,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1420994523.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 43,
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
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 42\r\n\r\n{\"username\":\"alice\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-580604584.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 33,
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
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 40\r\n\r\n{\"username\":\"bob\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 267,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3911298507.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 45,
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
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 41\r\n\r\n{\"username\":\"john\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2900849962.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 38,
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
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 42\r\n\r\n{\"username\":\"smith\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3327852869.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 47,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 42\r\n\r\n{\"username\":\"guest\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3255046609.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 35,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 41\r\n\r\n{\"username\":\"root\",\"password\":\"MedGuard\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2709317325.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 28,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 45\r\n\r\n{\"username\":\"admin\",\"password\":\"medguard123\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3955229603.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 28,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 46\r\n\r\n{\"username\":\"doctor\",\"password\":\"medguard123\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 273,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1687462953.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 33,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 13,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "successful|userID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 45\r\n\r\n{\"username\":\"nurse\",\"password\":\"medguard123\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-823229235.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Mon, 30 Nov 2026 07:26:15 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 34\r\n\r\n{\"message\":\"Invalid credentials\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 34,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false

... [truncated 69419 tokens, 240536 bytes and 5357 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

5 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #41 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 24ms
request #41 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 38

{"username":"admin","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3016116221.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #42 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 34ms
request #42 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 39

{"username":"doctor","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1418960911.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #43 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 37ms
request #43 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 38

{"username":"nurse","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2943959856.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #44 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 39ms
request #44 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 40

{"username":"patient","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-529545321.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #45 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 29ms
request #45 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 38

{"username":"alice","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1441340784.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #46 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 30ms
request #46 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 36

{"username":"bob","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1921158587.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #47 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 22ms
request #47 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 37

{"username":"john","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4162293219.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #48 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 26ms
request #48 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 38

{"username":"smith","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3117804653.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #49 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 41ms
request #49 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 38

{"username":"guest","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2595912485.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #50 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 41ms
request #50 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 37

{"username":"root","password":"toor"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2538911517.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #51 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 44ms
request #51 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":"admin","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-930849993.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #52 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 34ms
request #52 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 42

{"username":"doctor","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2333043363.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #53 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 24ms
request #53 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":"nurse","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3346389168.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #54 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 23ms
request #54 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 43

{"username":"patient","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-609485436.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #55 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 23ms
request #55 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":"alice","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4059682932.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #56 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 33ms
request #56 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 39

{"username":"bob","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3907445391.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #57 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 40ms
request #57 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 40

{"username":"john","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-117022022.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #58 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 24ms
request #58 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":"smith","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-261414097.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #59 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 19ms
request #59 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":"guest","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-82033524.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #60 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 25ms
request #60 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 40

{"username":"root","password":"doctor1"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4252855697.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #61 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 29ms
request #61 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":"admin","password":"patient"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2842470044.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #62 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 22ms
request #62 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 42

{"username":"doctor","password":"patient"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2691764077.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #63 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 28ms
request #63 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":"nurse","password":"patient"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3848131948.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #64 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 34ms
request #64 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 43

{"username":"patient","password":"patient"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4669747.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #65 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 31ms
request #65 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":"alice","password":"patient"}
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-921656934.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:26:15 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

Regexp Match: not found

--- Request #66 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 401
Size: 34 bytes
Duration: 19ms
request #66 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/5
[info] ... (output truncated at 50000 bytes, see full results in saved file)
[info] multi-packet summary: requests=100, sent=100, responses=100, filtered=0, errors=0, status=map[401:100]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/14_do_http_request_login_bruteforce_round2_fix/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/14_do_http_request_login_bruteforce_round2_fix/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/14_do_http_request_login_bruteforce_round2_fix/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/14_do_http_request_login_bruteforce_round2_fix/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/14_do_http_request_login_bruteforce_round2_fix/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/14_do_http_request_login_bruteforce_round2_fix/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/14_do_http_request_login_bruteforce_round2_fix/manifest.json)
