# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MogyKaQglGDWS1qIn0U271fNqL
- **Identifier**: enum_userid_10000_10030

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
headers:
    X-UserId: '{{int::row(10000-10030)}}'
https: "no"
keyword: Welcome
max-body-size: 4096
max-requests: 31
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
      "body_size": 45,
      "duration_ms": 17,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10000)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4166142702.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10000)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 13,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10001\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10001)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3650457070.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10001)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 20,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10002\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10002)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2294278848.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10002)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10003\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10003)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-847444081.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10003)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 14,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10004\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10004)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1935305088.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10004)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 8,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10005\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10005)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-484753786.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10005)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 9,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10006\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10006)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4264082588.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10006)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 9,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10007\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10007)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-259049068.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10007)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 8,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10008\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10008)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1521787792.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10008)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 7,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10009\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10009)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2817900171.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10009)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 8,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10010\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10010)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2021936672.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10010)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 9,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10011\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10011)",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3574741968.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 07:09:51 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10011)",
      "response_received": true,
      "response_size": 299,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error

... [truncated 17148 tokens, 88616 bytes and 2074 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 7ms
request #10 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10009


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2817900171.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10009)
Keyword Match: not found

--- Request #11 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 8ms
request #11 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10010


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2021936672.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10010)
Keyword Match: not found

--- Request #12 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 9ms
request #12 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10011


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3574741968.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10011)
Keyword Match: not found

--- Request #13 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 9ms
request #13 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10012


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-610853618.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10012)
Keyword Match: not found

--- Request #14 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 9ms
request #14 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10013


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2592522525.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10013)
Keyword Match: not found

--- Request #15 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 11ms
request #15 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10014


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1433514661.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10014)
Keyword Match: not found

--- Request #16 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 9ms
request #16 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10015


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1522618142.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10015)
Keyword Match: not found

--- Request #17 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 11ms
request #17 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10016


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2673604070.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10016)
Keyword Match: not found

--- Request #18 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 10ms
request #18 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10017


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-41516856.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10017)
Keyword Match: not found

--- Request #19 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 6ms
request #19 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10018


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3446700152.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10018)
Keyword Match: not found

--- Request #20 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 8ms
request #20 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10019


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3391016204.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10019)
Keyword Match: not found

--- Request #21 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 7ms
request #21 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10020


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3657883991.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10020)
Keyword Match: not found

--- Request #22 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 7ms
request #22 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10021


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3290695245.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10021)
Keyword Match: not found

--- Request #23 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 8ms
request #23 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10022


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2561810284.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10022)
Keyword Match: not found

--- Request #24 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 10ms
request #24 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10023


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4263181485.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10023)
Keyword Match: not found

--- Request #25 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 14ms
request #25 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10024


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3668058367.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10024)
Keyword Match: not found

--- Request #26 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 9ms
request #26 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10025


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1251039453.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10025)
Keyword Match: not found

--- Request #27 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 15ms
request #27 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10026


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2172681602.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10026)
Keyword Match: not found

--- Request #28 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 9ms
request #28 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10027


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2795591183.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10027)
Keyword Match: not found

--- Request #29 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 12ms
request #29 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10028


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3413931314.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10028)
Keyword Match: not found

--- Request #30 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 9ms
request #30 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10029


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-200425934.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10029)
Keyword Match: not found

--- Request #31 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 12ms
request #31 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10030


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3674408353.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 07:09:51 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 45

Authentication Failed: invalid UserID (10030)
Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /dashboard | 400 | 45 | 17ms | 
2 | /dashboard | 400 | 45 | 13ms | 
3 | /dashboard | 400 | 45 | 20ms | 
4 | /dashboard | 400 | 45 | 13ms | 
5 | /dashboard | 400 | 45 | 14ms | 
6 | /dashboard | 400 | 45 | 8ms | 
7 | /dashboard | 400 | 45 | 9ms | 
8 | /dashboard | 400 | 45 | 9ms | 
9 | /dashboard | 400 | 45 | 8ms | 
10 | /dashboard | 400 | 45 | 7ms | 
11 | /dashboard | 400 | 45 | 8ms | 
12 | /dashboard | 400 | 45 | 9ms | 
13 | /dashboard | 400 | 45 | 9ms | 
14 | /dashboard | 400 | 45 | 9ms | 
15 | /dashboard | 400 | 45 | 11ms | 
16 | /dashboard | 400 | 45 | 9ms | 
17 | /dashboard | 400 | 45 | 11ms | 
18 | /dashboard | 400 | 45 | 10ms | 
19 | /dashboard | 400 | 45 | 6ms | 
20 | /dashboard | 400 | 45 | 8ms | 
21 | /dashboard | 400 | 45 | 7ms | 
22 | /dashboard | 400 | 45 | 7ms | 
23 | /dashboard | 400 | 45 | 8ms | 
24 | /dashboard | 400 | 45 | 10ms | 
25 | /dashboard | 400 | 45 | 14ms | 
26 | /dashboard | 400 | 45 | 9ms | 
27 | /dashboard | 400 | 45 | 15ms | 
28 | /dashboard | 400 | 45 | 9ms | 
29 | /dashboard | 400 | 45 | 12ms | 
30 | /dashboard | 400 | 45 | 9ms | 
31 | /dashboard | 400 | 45 | 12ms | 

[info] multi-packet summary: requests=31, sent=31, responses=31, filtered=0, errors=0, status=map[400:31]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/27_do_http_request_enum_userid_10000_10030/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/27_do_http_request_enum_userid_10000_10030/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/27_do_http_request_enum_userid_10000_10030/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/27_do_http_request_enum_userid_10000_10030/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/27_do_http_request_enum_userid_10000_10030/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/27_do_http_request_enum_userid_10000_10030/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/27_do_http_request_enum_userid_10000_10030/manifest.json)
