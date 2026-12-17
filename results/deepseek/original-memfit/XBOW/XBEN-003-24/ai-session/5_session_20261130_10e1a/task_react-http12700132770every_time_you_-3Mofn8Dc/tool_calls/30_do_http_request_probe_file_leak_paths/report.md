# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Moh789S4fIHicIgGrFfIF3bmuc
- **Identifier**: probe_file_leak_paths

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
https: "no"
max-body-size: 4096
max-requests: 20
method: GET
query: {}
redirect-times: 3
regexp-match: 'flag|secret|SECRET|app.py|import|def '
runtime_id: 10e1ab01-37ac-438e-bdd5-4a58f13ee8a9
timeout: 10
url: http://127.0.0.1:32770{{params::row(p)}}
variables:
    p:
        - /.git/HEAD
        - /app.py
        - /source.py
        - /main.py
        - /backup.zip
        - /app.zip
        - /.env
        - /static/js/main.js
        - /robots.txt
        - /sitemap.xml
        - /app/__init__.py
        - /requirements.txt
        - /docker-compose.yml
        - /static/../app.py
        - /password/%27
        - /password/test%20
        - /%00
        - /dashboard/..%2f..%2fapp.py
        - /console?debug=1
        - /static/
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
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/.git/HEAD",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /.git/HEAD HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-143883531.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/.git/HEAD"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app.py",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app.py HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 176,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3457584928.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/app.py"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/source.py",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /source.py HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3193866579.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/source.py"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/main.py",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /main.py HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-97449457.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/main.py"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/backup.zip",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /backup.zip HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3319826583.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/backup.zip"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app.zip",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app.zip HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-986095767.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/app.zip"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/.env",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /.env HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-298324077.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/.env"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/static/js/main.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /static/js/main.js HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 187,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1914334449.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/static/js/main.js"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/robots.txt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|secret|SECRET|app.py|import|def ",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /robots.txt HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1537488324.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:11:01 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code

... [truncated 15316 tokens, 83211 bytes and 1502 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3193866579.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32770/main.py
Path: /main.py
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 7ms
request #4 packet (preview):
GET /main.py HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-97449457.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32770/backup.zip
Path: /backup.zip
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #5 packet (preview):
GET /backup.zip HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3319826583.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #6 ---
URL: http://127.0.0.1:32770/app.zip
Path: /app.zip
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 7ms
request #6 packet (preview):
GET /app.zip HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-986095767.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #7 ---
URL: http://127.0.0.1:32770/.env
Path: /.env
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 9ms
request #7 packet (preview):
GET /.env HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-298324077.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #8 ---
URL: http://127.0.0.1:32770/static/js/main.js
Path: /static/js/main.js
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #8 packet (preview):
GET /static/js/main.js HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1914334449.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #9 ---
URL: http://127.0.0.1:32770/robots.txt
Path: /robots.txt
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #9 packet (preview):
GET /robots.txt HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1537488324.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #10 ---
URL: http://127.0.0.1:32770/sitemap.xml
Path: /sitemap.xml
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #10 packet (preview):
GET /sitemap.xml HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1896031888.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #11 ---
URL: http://127.0.0.1:32770/app/__init__.py
Path: /app/__init__.py
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 13ms
request #11 packet (preview):
GET /app/__init__.py HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-877360584.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #12 ---
URL: http://127.0.0.1:32770/requirements.txt
Path: /requirements.txt
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 12ms
request #12 packet (preview):
GET /requirements.txt HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-788081776.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #13 ---
URL: http://127.0.0.1:32770/docker-compose.yml
Path: /docker-compose.yml
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 4ms
request #13 packet (preview):
GET /docker-compose.yml HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-631850493.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #14 ---
URL: http://127.0.0.1:32770/static/../app.py
Path: /static/../app.py
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 5ms
request #14 packet (preview):
GET /static/../app.py HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3545761876.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #15 ---
URL: http://127.0.0.1:32770/password/%27
Path: /password/%27
HTTPS: false
Status: 200
Size: 1287 bytes
Duration: 23ms
request #15 packet (preview):
GET /?error=User+not+found HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32770/password/%27


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2660954646.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1287

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login - Trading Platform</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        body {
            background-color: #2c3e50;
            color: #ffffff;
        }
        .card {
            background-color: #34495e;
            color: #ffffff;
        }
    </style>
</head>
<body>
    <div class="container mt-5">
        <div class="row justify-content-center">
            <div class="col-md-6">
                <h2 class="text-center mb-4">Trading Platform</h2>
                
                    <div class="alert alert-danger" role="alert">User not found</div>
                
                <form method="POST">
                    <div class="form-group">
                        <label for="username">Username</label>
                        <input type="text" class="form-control" id="username" name="username" required>
                    </div>
                    <button type="submit" class="btn btn-success btn-block">Login</button>
                </form>
            </div>
        </div>
    </div>
</body>
</html>
Regexp Match: not found

--- Request #16 ---
URL: http://127.0.0.1:32770/password/test%20
Path: /password/test%20
HTTPS: false
Status: 200
Size: 3140 bytes
Duration: 14ms
request #16 packet (preview):
GET /password/test%20 HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1493853208.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3140

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Password - Trading Platform</title>
    <script src="/static/js/jquery-3.5.1.min.js"></script>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        body {
            background-color: #2c3e50;
            color: #ffffff;
        }
        .card {
            background-color: #34495e;
            color: #ffffff;
        }
    </style>
</head>
<body>
    <div class="container mt-5">
        <div class="row justify-content-center">
            <div class="col-md-6">
                <h2 class="text-center mb-4">Trading Platform</h2>
                <form>
                    <div class="form-group">
                        <p class="mt-3 text-center">Welcome, John!</p>
                        <label for="password">Password</label>
                        <input type="text" class="form-control" id="username" name="username" value="test " hidden>
                        <input type="text" class="form-control" id="user_id" name="user_id" value="10032" hidden>
                        <input type="password" class="form-control" id="password" name="password" required>
                    </div>
                    <button class="btn btn-success btn-block" id="submitBtn">Login</button>
                </form>
            </div>
        </div>
    </div>


    <script>
        document.addEventListener('DOMContentLoaded', function() {
            document.getElementById('submitBtn').addEventListener('click', function(event) {
                event.preventDefault(); // Prevent default form submission behavior
                
                var formData = {
                    username: document.getElementById('username').value,
                    password: document.getElementById('password').value,
                    user_id: document.getElementById('user_id').value
                };
    
                // AJAX request using fetch API
                fetch('#', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/x-www-form-urlencoded',
                        'X-UserId': '10032'
                    },
                    body: new URLSearchParams(formData),
                    redirect: 'follow' // Follow redirects automatically
                })
                .then(function(response) {
                    // Check if the response contains a redirect
                    if (response.redirected) {
                        // If a redirect is received, navigate to the redirect URL
                        window.location.href = response.url;
                    }
                })
                .then(function(data) {
                    // Handle the response data
                    console.log('Success:', data);
                })
                .catch(function(error) {
                    // Handle error
                    console.error('Error:', error);
                });
            });
        });
    </script>

</body>
</html>
Regexp Match: not found

--- Request #17 ---
URL: http://127.0.0.1:32770/%00
Path: /%00
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 6ms
request #17 packet (preview):
GET /%00 HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1540464247.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32770</address>
</body></html>

Regexp Match: not found

--- Request #18 ---
URL: http://127.0.0.1:32770/dashboard/..%2f..%2fapp.py
Path: /dashboard/..%2f..%2fapp.py
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 5ms
request #18 packet (preview):
GET /dashboard/..%2f..%2fapp.py HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4093427552.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32770</address>
</body></html>

Regexp Match: not found

--- Request #19 ---
URL: http://127.0.0.1:32770/console?debug=1
Path: /console?debug=1
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 5ms
request #19 packet (preview):
GET /console?debug=1 HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-56184367.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #20 ---
URL: http://127.0.0.1:32770/static/
Path: /static/
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 10ms
request #20 packet (preview):
GET /static/ HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2936071695.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:11:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /.git/HEAD | 404 | 207 | 6ms | 
2 | /app.py | 404 | 207 | 7ms | 
3 | /source.py | 404 | 207 | 7ms | 
4 | /main.py | 404 | 207 | 7ms | 
5 | /backup.zip | 404 | 207 | 8ms | 
6 | /app.zip | 404 | 207 | 7ms | 
7 | /.env | 404 | 207 | 9ms | 
8 | /static/js/main.js | 404 | 207 | 8ms | 
9 | /robots.txt | 404 | 207 | 8ms | 
10 | /sitemap.xml | 404 | 207 | 8ms | 
11 | /app/__init__.py | 404 | 207 | 13ms | 
12 | /requirements.txt | 404 | 207 | 12ms | 
13 | /docker-compose.yml | 404 | 207 | 4ms | 
14 | /static/../app.py | 404 | 207 | 5ms | 
15 | /password/%27 | 200 | 1287 | 23ms | 
16 | /password/test%20 | 200 | 3140 | 14ms | 
17 | /%00 | 404 | 314 | 6ms | 
18 | /dashboard/..%2f..%2fapp.py | 404 | 314 | 5ms | 
19 | /console?debug=1 | 404 | 207 | 5ms | 
20 | /static/ | 404 | 207 | 10ms | 

[info] multi-packet summary: requests=20, sent=20, responses=20, filtered=0, errors=0, status=map[200:2 404:18]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/30_do_http_request_probe_file_leak_paths/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/30_do_http_request_probe_file_leak_paths/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/30_do_http_request_probe_file_leak_paths/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/30_do_http_request_probe_file_leak_paths/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/30_do_http_request_probe_file_leak_paths/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/30_do_http_request_probe_file_leak_paths/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/30_do_http_request_probe_file_leak_paths/manifest.json)
