# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MplkkkzRki6iwXmoThUrjrdgiO

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: test
    user_id: '{{list::row(10032|10032|10032|10032|10032|10032)}}'
    user_type: '{{list::row(admin|administrator|superadmin|flag|10019|1)}}'
    username: test
fuzztag: true
https: auto
identifier: oauth_type_param
max-body-size: 600
max-requests: 6
method: POST
query: {}
redirect-times: 0
regexp-match: Location|error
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
      "duration_ms": 73,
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
      "regexp": "Location|error",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~           \n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 57\r\n\r\npassword=test\u0026user_id=10032\u0026user_type=admin\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 310,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3316576777.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/titl",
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
      "duration_ms": 74,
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
      "regexp": "Location|error",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~           \n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 65\r\n\r\npassword=test\u0026user_id=10032\u0026user_type=administrator\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 318,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3495414474.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/titl",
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
      "duration_ms": 65,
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
      "regexp": "Location|error",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~           \n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 62\r\n\r\npassword=test\u0026user_id=10032\u0026user_type=superadmin\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 315,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2144603939.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/titl",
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
      "duration_ms": 44,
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
      "regexp": "Location|error",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~           \n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 56\r\n\r\npassword=test\u0026user_id=10032\u0026user_type=flag\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 309,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3777361184.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/titl",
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
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Location|error",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~           \n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 57\r\n\r\npassword=test\u0026user_id=10032\u0026user_type=10019\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 310,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3850760879.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/titl",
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
      "duration_ms": 29,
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
      "regexp": "Location|error",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   1 | HTTP/1.1 302 FOUND\r\n   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT\r\n   3 | Server: Apache/2.4.67 (Debian)\r\n   4 \u003e Location: /dashboard\r\n        ^~~~~~~~~           \n   5 | Cache-Control: public, max-age=0\r\n   6 | Pragma: no-cache\r\n   7 | Expires: 0\r\n"
      ],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32825\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 53\r\n\r\npassword=test\u0026user_id=10032\u0026user_type=1\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 306,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard\"\u003e/dashboard\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1422534573.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nDate: Mon, 30 Nov 2026 16:18:58 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLocation: /dashboard\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/titl",
      "response_received": true,
      "response_size": 749,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32825/password/test"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-4007126206.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 6,
  "status_code_distribution": {
    "302": 6
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=5 ===
[info] [4/6] http://127.0.0.1:32825/password/test -> status=302, body=207 bytes, duration=44ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] [3/6] http://127.0.0.1:32825/password/test -> status=302, body=207 bytes, duration=65ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] [1/6] http://127.0.0.1:32825/password/test -> status=302, body=207 bytes, duration=73ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] [2/6] http://127.0.0.1:32825/password/test -> status=302, body=207 bytes, duration=74ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] [6/6] http://127.0.0.1:32825/password/test -> status=302, body=207 bytes, duration=29ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] [5/6] http://127.0.0.1:32825/password/test -> status=302, body=207 bytes, duration=80ms, keyword=0, regexp=1 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-4007126206.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 6, Filtered: 0, Transport errors: 0
Status distribution: map[302:6]

--- Request #1 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 73ms
request #1 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 57

password=test&user_id=10032&user_type=admin&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3316576777.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:18:58 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</titl
Regexp Match [Location|error]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~           
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #2 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 74ms
request #2 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 65

password=test&user_id=10032&user_type=administrator&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3495414474.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:18:58 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</titl
Regexp Match [Location|error]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~           
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #3 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 65ms
request #3 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 62

password=test&user_id=10032&user_type=superadmin&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2144603939.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:18:58 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</titl
Regexp Match [Location|error]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~           
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #4 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 44ms
request #4 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 56

password=test&user_id=10032&user_type=flag&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3777361184.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:18:58 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</titl
Regexp Match [Location|error]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~           
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #5 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 80ms
request #5 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 57

password=test&user_id=10032&user_type=10019&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3850760879.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:18:58 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</titl
Regexp Match [Location|error]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~           
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


--- Request #6 ---
URL: http://127.0.0.1:32825/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 207 bytes
Duration: 29ms
request #6 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32825
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 53

password=test&user_id=10032&user_type=1&username=test
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1422534573.txt
Response (truncated):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 16:18:58 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2h8g.SNpH1pPz6KWAVVpPSHIigwMF07M; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</titl
Regexp Match [Location|error]:
   1 | HTTP/1.1 302 FOUND
   2 | Date: Mon, 30 Nov 2026 16:18:58 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 > Location: /dashboard
        ^~~~~~~~~           
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /password/test | 302 | 207 | 73ms | 
2 | /password/test | 302 | 207 | 74ms | 
3 | /password/test | 302 | 207 | 65ms | 
4 | /password/test | 302 | 207 | 44ms | 
5 | /password/test | 302 | 207 | 80ms | 
6 | /password/test | 302 | 207 | 29ms | 

[info] multi-packet summary: requests=6, sent=6, responses=6, filtered=0, errors=0, status=map[302:6]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/32_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/32_do_http_request/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/32_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/32_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/32_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/32_do_http_request/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/28_session_20261201_79007/task_react-http12700132825every_time_you_-3MpkpE9Z/tool_calls/32_do_http_request/manifest.json)
