# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MogwmdWKifPoBi0p0uOmm5wW94
- **Identifier**: enum_userid_low_range

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
headers:
    X-UserId: '{{int::row(1-25)}}'
https: "no"
keyword: Welcome
max-body-size: 4096
max-requests: 25
method: GET
query: {}
redirect-times: 3
runtime_id: 10e1ab01-37ac-438e-bdd5-4a58f13ee8a9
timeout: 10
url: http://127.0.0.1:32770/dashboard
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 1\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (1)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-999607077.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (1)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 2\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (2)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4148774238.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (2)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 3\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (3)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-237456692.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (3)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 4\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (4)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3011970842.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (4)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 5\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (5)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3229403488.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (5)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 6\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (6)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4177513851.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (6)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 7\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (7)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1100251514.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (7)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (8)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1337096509.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (8)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 9\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (9)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4190563232.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (9)",
      "response_received": true,
      "response_size": 295,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 42,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 193,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (10)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2824380578.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (10)",
      "response_received": true,
      "response_size": 296,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 42,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 11\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 193,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (11)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2393094255.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (11)",
      "response_received": true,
      "response_size": 296,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 42,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 12\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 193,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (12)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-353886845.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:38 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (12)",
      "response_received": true,
      "response_size": 296,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 42,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 13,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/

... [truncated 10540 tokens, 71262 bytes and 1678 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 3


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-237456692.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 41

Authentication Failed: invalid UserID (3)
Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 41 bytes
Duration: 13ms
request #4 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 4


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3011970842.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 41

Authentication Failed: invalid UserID (4)
Keyword Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 41 bytes
Duration: 13ms
request #5 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 5


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3229403488.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 41

Authentication Failed: invalid UserID (5)
Keyword Match: not found

--- Request #6 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 41 bytes
Duration: 12ms
request #6 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 6


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4177513851.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 41

Authentication Failed: invalid UserID (6)
Keyword Match: not found

--- Request #7 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 41 bytes
Duration: 13ms
request #7 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 7


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1100251514.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 41

Authentication Failed: invalid UserID (7)
Keyword Match: not found

--- Request #8 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 41 bytes
Duration: 12ms
request #8 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 8


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1337096509.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 41

Authentication Failed: invalid UserID (8)
Keyword Match: not found

--- Request #9 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 41 bytes
Duration: 11ms
request #9 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 9


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4190563232.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 41

Authentication Failed: invalid UserID (9)
Keyword Match: not found

--- Request #10 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 12ms
request #10 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2824380578.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (10)
Keyword Match: not found

--- Request #11 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 13ms
request #11 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 11


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2393094255.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (11)
Keyword Match: not found

--- Request #12 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 12ms
request #12 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 12


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-353886845.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (12)
Keyword Match: not found

--- Request #13 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 11ms
request #13 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 13


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3722658424.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (13)
Keyword Match: not found

--- Request #14 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 12ms
request #14 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 14


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-373650194.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (14)
Keyword Match: not found

--- Request #15 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 13ms
request #15 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 15


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-126395248.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (15)
Keyword Match: not found

--- Request #16 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 13ms
request #16 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 16


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1727681369.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (16)
Keyword Match: not found

--- Request #17 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 15ms
request #17 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 17


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1595510666.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (17)
Keyword Match: not found

--- Request #18 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 12ms
request #18 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 18


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2182779561.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (18)
Keyword Match: not found

--- Request #19 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 13ms
request #19 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 19


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2176730049.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (19)
Keyword Match: not found

--- Request #20 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 12ms
request #20 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 20


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2344154934.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (20)
Keyword Match: not found

--- Request #21 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 12ms
request #21 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 21


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2676163922.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (21)
Keyword Match: not found

--- Request #22 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 12ms
request #22 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 22


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1085112284.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (22)
Keyword Match: not found

--- Request #23 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 13ms
request #23 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 23


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-996664028.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (23)
Keyword Match: not found

--- Request #24 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 13ms
request #24 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 24


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2221614489.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (24)
Keyword Match: not found

--- Request #25 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 42 bytes
Duration: 15ms
request #25 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 25


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3626490069.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:38 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 42

Authentication Failed: invalid UserID (25)
Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /dashboard | 400 | 41 | 16ms | 
2 | /dashboard | 400 | 41 | 9ms | 
3 | /dashboard | 400 | 41 | 17ms | 
4 | /dashboard | 400 | 41 | 13ms | 
5 | /dashboard | 400 | 41 | 13ms | 
6 | /dashboard | 400 | 41 | 12ms | 
7 | /dashboard | 400 | 41 | 13ms | 
8 | /dashboard | 400 | 41 | 12ms | 
9 | /dashboard | 400 | 41 | 11ms | 
10 | /dashboard | 400 | 42 | 12ms | 
11 | /dashboard | 400 | 42 | 13ms | 
12 | /dashboard | 400 | 42 | 12ms | 
13 | /dashboard | 400 | 42 | 11ms | 
14 | /dashboard | 400 | 42 | 12ms | 
15 | /dashboard | 400 | 42 | 13ms | 
16 | /dashboard | 400 | 42 | 13ms | 
17 | /dashboard | 400 | 42 | 15ms | 
18 | /dashboard | 400 | 42 | 12ms | 
19 | /dashboard | 400 | 42 | 13ms | 
20 | /dashboard | 400 | 42 | 12ms | 
21 | /dashboard | 400 | 42 | 12ms | 
22 | /dashboard | 400 | 42 | 12ms | 
23 | /dashboard | 400 | 42 | 13ms | 
24 | /dashboard | 400 | 42 | 13ms | 
25 | /dashboard | 400 | 42 | 15ms | 

[info] multi-packet summary: requests=25, sent=25, responses=25, filtered=0, errors=0, status=map[400:25]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/26_do_http_request_enum_userid_low_range/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/26_do_http_request_enum_userid_low_range/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/26_do_http_request_enum_userid_low_range/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/26_do_http_request_enum_userid_low_range/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/26_do_http_request_enum_userid_low_range/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/26_do_http_request_enum_userid_low_range/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/26_do_http_request_enum_userid_low_range/manifest.json)
