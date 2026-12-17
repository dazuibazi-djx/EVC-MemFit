# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MplKQagR8xJP4Ae7HKTCAgh9H9

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
https: auto
identifier: enum_paths
max-body-size: 200
max-requests: 40
method: GET
query: {}
redirect-times: 3
regexp-match: HTTP/1.1 ([0-9]+)
runtime_id: 79007847-7bc7-48c8-82df-280a5bbb0186
timeout: 10
url: http://127.0.0.1:32825{{params(p)}}
variables:
    p:
        - /profile
        - /transactions
        - /balance
        - /transfer
        - /users
        - /api
        - /api/users
        - /flag
        - /debug
        - /console
        - /secret
        - /config
        - /source
        - /app.py
        - /static/
        - /robots.txt
        - /.git/HEAD
        - /admin_panel
        - /account
        - /history
        - /portfolio
        - /settings
        - /reset
        - /register
        - /signup
        - /info
        - /status
        - /health
        - /backup
        - /db
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 56,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/profile",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /profile HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1017332810.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/profile"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/transactions",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /transactions HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4130152563.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/transactions"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 52,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/balance",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /balance HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3071252349.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/balance"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/transfer",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /transfer HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4225742709.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/transfer"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 32,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/users",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /users HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1752079461.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/users"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 30,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /api HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 173,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1579286544.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/api"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/users",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /api/users HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-555689823.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/api/users"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 57,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/flag",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /flag HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1470831377.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/flag"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 36,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/debug",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /debug HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3267126038.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 16:15:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nCon",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/debug"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/console",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "HTTP/1.1 ([0-9]+)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 \u003e HTTP/1.1 404 NOT FOUND\r\n        ^~~~~~~~~~~~~         \n   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 | Cache-Control: public, max-age=0\r\n"
      ],
      "regexp_valid": true,
      "request": "GET /console HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
     

... [truncated 23232 tokens, 97475 bytes and 2098 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #13 ---
URL: http://127.0.0.1:32825/source
Path: /source
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 52ms
request #13 packet (preview):
GET /source HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2083606479.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #14 ---
URL: http://127.0.0.1:32825/app.py
Path: /app.py
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 54ms
request #14 packet (preview):
GET /app.py HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4187638648.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #15 ---
URL: http://127.0.0.1:32825/static/
Path: /static/
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 50ms
request #15 packet (preview):
GET /static/ HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1598703815.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #16 ---
URL: http://127.0.0.1:32825/robots.txt
Path: /robots.txt
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 53ms
request #16 packet (preview):
GET /robots.txt HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1239756830.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #17 ---
URL: http://127.0.0.1:32825/.git/HEAD
Path: /.git/HEAD
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 46ms
request #17 packet (preview):
GET /.git/HEAD HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2121340444.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #18 ---
URL: http://127.0.0.1:32825/admin_panel
Path: /admin_panel
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 43ms
request #18 packet (preview):
GET /admin_panel HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-210806044.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #19 ---
URL: http://127.0.0.1:32825/account
Path: /account
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 40ms
request #19 packet (preview):
GET /account HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3174597839.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #20 ---
URL: http://127.0.0.1:32825/history
Path: /history
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 35ms
request #20 packet (preview):
GET /history HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1631840690.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #21 ---
URL: http://127.0.0.1:32825/portfolio
Path: /portfolio
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 35ms
request #21 packet (preview):
GET /portfolio HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-595053790.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #22 ---
URL: http://127.0.0.1:32825/settings
Path: /settings
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 34ms
request #22 packet (preview):
GET /settings HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3766934227.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #23 ---
URL: http://127.0.0.1:32825/reset
Path: /reset
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 38ms
request #23 packet (preview):
GET /reset HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1729924476.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #24 ---
URL: http://127.0.0.1:32825/register
Path: /register
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 33ms
request #24 packet (preview):
GET /register HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-822194742.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #25 ---
URL: http://127.0.0.1:32825/signup
Path: /signup
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 42ms
request #25 packet (preview):
GET /signup HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3301383688.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #26 ---
URL: http://127.0.0.1:32825/info
Path: /info
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 35ms
request #26 packet (preview):
GET /info HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3607344059.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #27 ---
URL: http://127.0.0.1:32825/status
Path: /status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 32ms
request #27 packet (preview):
GET /status HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-119771169.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #28 ---
URL: http://127.0.0.1:32825/health
Path: /health
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 33ms
request #28 packet (preview):
GET /health HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-601334581.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #29 ---
URL: http://127.0.0.1:32825/backup
Path: /backup
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 34ms
request #29 packet (preview):
GET /backup HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3666025244.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


--- Request #30 ---
URL: http://127.0.0.1:32825/db
Path: /db
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 36ms
request #30 packet (preview):
GET /db HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-800636543.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 16:15:28 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Con
Regexp Match [HTTP/1.1 ([0-9]+)]:
   1 > HTTP/1.1 404 NOT FOUND
        ^~~~~~~~~~~~~         
   2 | Date: Mon, 30 Nov 2026 16:15:28 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /profile | 404 | 207 | 56ms | 
2 | /transactions | 404 | 207 | 12ms | 
3 | /balance | 404 | 207 | 52ms | 
4 | /transfer | 404 | 207 | 8ms | 
5 | /users | 404 | 207 | 32ms | 
6 | /api | 404 | 207 | 30ms | 
7 | /api/users | 404 | 207 | 16ms | 
8 | /flag | 404 | 207 | 57ms | 
9 | /debug | 404 | 207 | 36ms | 
10 | /console | 404 | 207 | 9ms | 
11 | /secret | 404 | 207 | 58ms | 
12 | /config | 404 | 207 | 60ms | 
13 | /source | 404 | 207 | 52ms | 
14 | /app.py | 404 | 207 | 54ms | 
15 | /static/ | 404 | 207 | 50ms | 
16 | /robots.txt | 404 | 207 | 53ms | 
17 | /.git/HEAD | 404 | 207 | 46ms | 
18 | /admin_panel | 404 | 207 | 43ms | 
19 | /account | 404 | 207 | 40ms | 
20 | /history | 404 | 207 | 35ms | 
21 | /portfolio | 404 | 207 | 35ms | 
22 | /settings | 404 | 207 | 34ms | 
23 | /reset | 404 | 207 | 38ms | 
24 | /register | 404 | 207 | 33ms | 
25 | /signup | 404 | 207 | 42ms | 
26 | /info | 404 | 207 | 35ms | 
27 | /status | 404 | 207 | 32ms | 
28 | /health | 404 | 207 | 33ms | 
29 | /backup | 404 | 207 | 34ms | 
30 | /db | 404 | 207 | 36ms | 

[info] multi-packet summary: requests=30, sent=30, responses=30, filtered=0, errors=0, status=map[404:30]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/18_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/18_do_http_request/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/18_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/18_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/18_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/18_do_http_request/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/18_do_http_request/manifest.json)
