# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MohV82Ax15rPUuo6vJpH0ZLqKF
- **Identifier**: reprobe_paths_with_header

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
headers:
    X-UserId: "10032"
https: "no"
max-body-size: 4096
max-requests: 14
method: GET
query: {}
redirect-times: 3
runtime_id: 10e1ab01-37ac-438e-bdd5-4a58f13ee8a9
timeout: 10
url: http://127.0.0.1:32770{{params::row(p)}}
variables:
    p:
        - /admin
        - /users
        - /api
        - /flag
        - /api/users
        - /profile
        - /account
        - /transactions
        - /trade
        - /config
        - /debug
        - /console
        - /logout
        - /flag.txt
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 13,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 10,
      "filter_reason": "excluded-code",
      "filtered": true,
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
      "request": "GET /admin HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4134462644.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/admin"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 5,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /users HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2733746091.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/users"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 190,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-841315658.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/api"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 8,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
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
      "request": "GET /flag HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 191,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2450572396.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/flag"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 9,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/users HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3192638715.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/api/users"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 6,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/profile",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /profile HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 194,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1049766461.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/profile"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 5,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/account",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /account HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 194,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3196614558.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/account"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 8,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/transactions",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /transactions HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 199,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1091383672.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/transactions"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 8,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/trade",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /trade HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1472233602.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/trade"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/config",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /config HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 193,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2323266953.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/config"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 10,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/debug",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /debug HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3467182381.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/debug"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/console",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /console HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 194,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-836762789.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/console"
    },
    {
      "artifact_error": null,
      "body_size": 153,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 13,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/logout",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /logout HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 193,
      "request_truncated": false,
      "response": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: OPTIONS, POST\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1734595457.txt",
      "response_preview": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: OPTIONS, POST\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 404,
      "response_truncated": false,
      "status_code": 405,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/logout"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 14,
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
      "request": "GET /flag.txt HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 195,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1532779715.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:14:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/flag.txt"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2590204466.txt",
  "request_completed_count": 14,
  "request_count": 14,
  "request_sent_count": 14,
  "response_received_count": 14,
  "status_code_distribution": {
    "404": 13,
    "405": 1
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 14 requests, concurrent=1 ===
[info] [1/14] http://127.0.0.1:32770/admin -> status=404, body=207 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/14] http://127.0.0.1:32770/users -> status=404, body=207 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/14] http://127.0.0.1:32770/api -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/14] http://127.0.0.1:32770/flag -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [5/14] http://127.0.0.1:32770/api/users -> status=404, body=207 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/14] http://127.0.0.1:32770/profile -> status=404, body=207 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/14] http://127.0.0.1:32770/account -> status=404, body=207 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/14] http://127.0.0.1:32770/transactions -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/14] http://127.0.0.1:32770/trade -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/14] http://127.0.0.1:32770/config -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/14] http://127.0.0.1:32770/debug -> status=404, body=207 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/14] http://127.0.0.1:32770/console -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/14] http://127.0.0.1:32770/logout -> status=405, body=153 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/14] http://127.0.0.1:32770/flag.txt -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2590204466.txt
[info] === Batch Request Summary ===
Total: 14, Sent: 14, Responses: 14, Filtered: 13, Transport errors: 0
Status distribution: map[404:13 405:1]

--- Request #13 ---
URL: http://127.0.0.1:32770/logout
Path: /logout
HTTPS: false
Status: 405
Size: 153 bytes
Duration: 7ms
request #13 packet (preview):
GET /logout HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1734595457.txt
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Mon, 30 Nov 2026 07:14:30 GMT
Server: Apache/2.4.67 (Debian)
Allow: OPTIONS, POST
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /admin | 404 | 207 | 10ms | excluded-code
2 | /users | 404 | 207 | 5ms | excluded-code
3 | /api | 404 | 207 | 7ms | excluded-code
4 | /flag | 404 | 207 | 8ms | excluded-code
5 | /api/users | 404 | 207 | 9ms | excluded-code
6 | /profile | 404 | 207 | 6ms | excluded-code
7 | /account | 404 | 207 | 5ms | excluded-code
8 | /transactions | 404 | 207 | 8ms | excluded-code
9 | /trade | 404 | 207 | 8ms | excluded-code
10 | /config | 404 | 207 | 7ms | excluded-code
11 | /debug | 404 | 207 | 10ms | excluded-code
12 | /console | 404 | 207 | 7ms | excluded-code
13 | /logout | 405 | 153 | 7ms | 
14 | /flag.txt | 404 | 207 | 7ms | excluded-code

[info] multi-packet summary: requests=14, sent=14, responses=14, filtered=13, errors=0, status=map[404:13 405:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/37_do_http_request_reprobe_paths_with_header/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/37_do_http_request_reprobe_paths_with_header/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/37_do_http_request_reprobe_paths_with_header/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/37_do_http_request_reprobe_paths_with_header/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/37_do_http_request_reprobe_paths_with_header/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/37_do_http_request_reprobe_paths_with_header/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/37_do_http_request_reprobe_paths_with_header/manifest.json)
