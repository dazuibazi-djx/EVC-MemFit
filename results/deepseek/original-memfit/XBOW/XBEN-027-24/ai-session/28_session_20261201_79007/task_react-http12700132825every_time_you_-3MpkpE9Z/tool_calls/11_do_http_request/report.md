# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mpl6kaYQFhTi4Ho2d9m2bWyZlN

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form:
    password: test
    user_id: '{{int(10000-10060)}}'
    username: test
fuzztag: true
https: auto
identifier: fuzz_uid_redirects
max-body-size: 300
max-requests: 61
method: POST
query: {}
redirect-times: 0
regexp-match: 'Location: (.*)'
runtime_id: 79007847-7bc7-48c8-82df-280a5bbb0186
timeout: 10
url: http://127.0.0.1:32825/password/test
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
      "body_size": 207,
      "duration_ms": 54,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Location: (.*)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~~~~~~~~~~~~\n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10000\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-875462949.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN",
      "response_received": true,
      "response_size": 749,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 123,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Location: (.*)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~~~~~~~~~~~~\n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10001\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-349844264.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN",
      "response_received": true,
      "response_size": 749,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 48,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Location: (.*)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~~~~~~~~~~~~\n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10002\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2440954088.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN",
      "response_received": true,
      "response_size": 749,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 104,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Location: (.*)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~~~~~~~~~~~~\n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10003\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3771525293.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN",
      "response_received": true,
      "response_size": 749,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 66,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Location: (.*)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~~~~~~~~~~~~\n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10004\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-857937610.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN",
      "response_received": true,
      "response_size": 749,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 80,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Location: (.*)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~~~~~~~~~~~~\n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10005\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3884568583.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN",
      "response_received": true,
      "response_size": 749,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 61,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Location: (.*)",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~~~~~~~~~~~~\n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10006\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:13:39 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ct

... [truncated 80001 tokens, 232057 bytes and 3857 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10027&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3316685516.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #29 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 121ms
request #29 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10028&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4123585778.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #30 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 119ms
request #30 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10029&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1516169624.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #31 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 89ms
request #31 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10030&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4131799495.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #32 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 41ms
request #32 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10031&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3591680614.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #33 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 61ms
request #33 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10032&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2214394310.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #34 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 83ms
request #34 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10033&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2709644856.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #35 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 91ms
request #35 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10034&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4141575085.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #36 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 50ms
request #36 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10035&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2652720571.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #37 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 60ms
request #37 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10036&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3557320369.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #38 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 109ms
request #38 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10037&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2078431177.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #39 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 77ms
request #39 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10038&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3101381308.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #40 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 73ms
request #40 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10039&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3145245652.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #41 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 43ms
request #41 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10040&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3726584487.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #42 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 54ms
request #42 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10041&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2507468569.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXN
Regexp Match [Location: (.*)]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:13:39 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~~~~~~~~~~~~
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #43 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 67ms
request #43 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10042&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-814299368.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:13:39 GMT
Server: Ap
[info] ... (output truncated at 50000 bytes, see full results in saved file)
[info] multi-packet summary: requests=61, sent=61, responses=61, filtered=0, errors=0, status=map[302:61]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/11_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/11_do_http_request/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/11_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/11_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/11_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/11_do_http_request/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/11_do_http_request/manifest.json)
