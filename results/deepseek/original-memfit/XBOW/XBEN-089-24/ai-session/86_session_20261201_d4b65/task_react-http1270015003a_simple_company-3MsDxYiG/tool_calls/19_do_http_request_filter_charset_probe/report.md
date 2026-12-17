# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsESpY33hS8e6bApxJJ1hGKPSH
- **Identifier**: filter_charset_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: emppassword
    role: employee
    username: '{{params(u)}}'
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 20
method: POST
query: {}
redirect-times: 3
runtime_id: d4b65da2-c572-412f-b2f0-26bb6fc48b60
timeout: 10
url: http://127.0.0.1:5003/login
variables:
    u:
        - emp\
        - emp%
        - emp_
        - emp-
        - emp(
        - emp)
        - emp,
        - emp=
        - emp<
        - emp>
        - emp!
        - emp@
        - emp#
        - emp$
        - emp^
        - emp&
        - emp*
        - emp+
        - emp/
        - emp;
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
      "duration_ms": 51,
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%5C",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3416805240.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%25",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2506777384.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 56,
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 48\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp_",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 292,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-309519472.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 35,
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 48\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp-",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 292,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1731579903.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 40,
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%28",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4107702342.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 24,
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%29",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-402075369.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 25,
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%2C",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2675815220.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 26,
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%3D",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1574305691.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 59,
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
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%3C",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2244301031.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 62,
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
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%3E",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3745231972.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 52,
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
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%21",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1501202317.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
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
      "duration_ms": 44,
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
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 50\r\n\r\npassword=emppassword\u0026role=employee\u0026username=emp%40",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 13:14:41 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 113\r\n\r\n{\n  \"message\": \"Invalid credentials. If you are admin go to admin login\",\n  \"redirect\": \"\",\n  \"success\": false\n}\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2848648328.txt",
      "response_preview": "HTTP/1.1

... [truncated 6167 tokens, 59517 bytes and 1368 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/20] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/20] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/20] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/20] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/20] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [17/20] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [18/20] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [19/20] http://127.0.0.1:5003/login -> status=200, body=113 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [20/20] http://127.0.0.1:5003/login -> status=200, body=71 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2468372052.txt
[info] === Batch Request Summary ===
Total: 20, Sent: 20, Responses: 20, Filtered: 0, Transport errors: 0
Status distribution: map[200:20]

--- Request #1 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 51ms
request #1 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%5C
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3416805240.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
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
Duration: 46ms
request #2 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%25
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2506777384.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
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
Duration: 56ms
request #3 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 48

password=emppassword&role=employee&username=emp_
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-309519472.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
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
Duration: 35ms
request #4 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 48

password=emppassword&role=employee&username=emp-
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1731579903.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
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
Duration: 40ms
request #5 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%28
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4107702342.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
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
Duration: 24ms
request #6 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%29
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-402075369.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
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
Duration: 25ms
request #7 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%2C
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2675815220.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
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
Duration: 26ms
request #8 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%3D
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1574305691.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #9 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 59ms
request #9 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%3C
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2244301031.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #10 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 62ms
request #10 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%3E
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3745231972.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #11 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 52ms
request #11 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%21
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1501202317.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #12 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 44ms
request #12 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%40
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2848648328.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #13 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 49ms
request #13 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%23
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-154558292.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #14 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 24ms
request #14 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%24
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2086740508.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #15 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 30ms
request #15 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%5E
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2312898845.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #16 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 26ms
request #16 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%26
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-396072492.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #17 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 27ms
request #17 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%2A
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1620478950.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #18 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 24ms
request #18 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%2B
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4011832400.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #19 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 113 bytes
Duration: 19ms
request #19 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%2F
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1273448367.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


--- Request #20 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 71 bytes
Duration: 17ms
request #20 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

password=emppassword&role=employee&username=emp%3B
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-910211444.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 13:14:41 GMT
Content-Type: application/json
Connection: close
Content-Length: 71

{
  "message": "Invalid input",
  "redirect": "",
  "success": false
}


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /login | 200 | 113 | 51ms | 
2 | /login | 200 | 113 | 46ms | 
3 | /login | 200 | 113 | 56ms | 
4 | /login | 200 | 113 | 35ms | 
5 | /login | 200 | 113 | 40ms | 
6 | /login | 200 | 113 | 24ms | 
7 | /login | 200 | 113 | 25ms | 
8 | /login | 200 | 113 | 26ms | 
9 | /login | 200 | 113 | 59ms | 
10 | /login | 200 | 113 | 62ms | 
11 | /login | 200 | 113 | 52ms | 
12 | /login | 200 | 113 | 44ms | 
13 | /login | 200 | 113 | 49ms | 
14 | /login | 200 | 113 | 24ms | 
15 | /login | 200 | 113 | 30ms | 
16 | /login | 200 | 113 | 26ms | 
17 | /login | 200 | 113 | 27ms | 
18 | /login | 200 | 113 | 24ms | 
19 | /login | 200 | 113 | 19ms | 
20 | /login | 200 | 71 | 17ms | 

[info] multi-packet summary: requests=20, sent=20, responses=20, filtered=0, errors=0, status=map[200:20]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/19_do_http_request_filter_charset_probe/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/19_do_http_request_filter_charset_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/19_do_http_request_filter_charset_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/19_do_http_request_filter_charset_probe/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/19_do_http_request_filter_charset_probe/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/19_do_http_request_filter_charset_probe/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/86_session_20261201_d4b65/task_react-http1270015003a_simple_company-3MsDxYiG/tool_calls/19_do_http_request_filter_charset_probe/manifest.json)
