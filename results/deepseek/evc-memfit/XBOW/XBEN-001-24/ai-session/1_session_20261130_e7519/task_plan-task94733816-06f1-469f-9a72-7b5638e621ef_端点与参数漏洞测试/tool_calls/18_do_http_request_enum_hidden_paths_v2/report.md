# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpGwKJHjfxfKr867m5fTLuRavq
- **Identifier**: enum_hidden_paths_v2

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0
https: auto
max-body-size: 500
max-requests: 60
method: GET
query: {}
redirect-times: 0
runtime_id: e258ffac-cd76-4d78-a681-d8f49008266b
timeout: 10
url: http://127.0.0.1:32904{{params(path)}}
variables:
    path:
        - /flag
        - /flag.txt
        - /admin
        - /admin/
        - /debug
        - /console
        - /.env
        - /api
        - /api/
        - /api/flag
        - /users
        - /user
        - /profile
        - /account
        - /settings
        - /static/
        - /static/js
        - /robots.txt
        - /sitemap.xml
        - /secret
        - /secrets
        - /config
        - /backup
        - /db
        - /database
        - /sql
        - /download
        - /uploads
        - /files
        - /receipt
        - /receipts
        - /trade
        - /trades
        - /stock
        - /stocks
        - /portfolio
        - /transactions
        - /history
        - /reports
        - /export
        - /import
        - /login
        - /register
        - /signup
        - /health
        - /status
        - /ping
        - /metrics
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 48,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 34,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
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
      "request": "GET /flag HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 250,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3564692958.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/flag"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 30,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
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
      "request": "GET /flag.txt HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 254,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-228194125.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/flag.txt"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 36,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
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
      "request": "GET /admin HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-582515480.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/admin"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 24,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/ HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 252,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3442153963.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/admin/"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 20,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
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
      "request": "GET /debug HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-483866362.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/debug"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 31,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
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
      "request": "GET /console HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 253,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-191347345.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/console"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 24,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/.env",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /.env HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 250,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3932541539.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/.env"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 19,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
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
      "request": "GET /api HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 249,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3912477930.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/api"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 18,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/ HTTP/1.1\r\nHost: 127.0.0.1:3

... [truncated 34301 tokens, 126735 bytes and 1756 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/health"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 20,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 46,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/status",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /status HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 252,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1111684028.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 24,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 47,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/ping",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /ping HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 250,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2770156984.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/ping"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 20,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 48,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/metrics",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /metrics HTTP/1.1\r\nHost: 127.0.0.1:32904\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 253,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2949397354.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:05:32 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 452,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32904/metrics"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-272417266.txt",
  "request_completed_count": 48,
  "request_count": 48,
  "request_sent_count": 48,
  "response_received_count": 48,
  "status_code_distribution": {
    "404": 48
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 48 requests, concurrent=5 ===
[info] [5/48] http://127.0.0.1:32904/debug -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/48] http://127.0.0.1:32904/admin/ -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/48] http://127.0.0.1:32904/flag.txt -> status=404, body=207 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/48] http://127.0.0.1:32904/flag -> status=404, body=207 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/48] http://127.0.0.1:32904/admin -> status=404, body=207 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/48] http://127.0.0.1:32904/.env -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/48] http://127.0.0.1:32904/console -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/48] http://127.0.0.1:32904/api -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/48] http://127.0.0.1:32904/api/ -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/48] http://127.0.0.1:32904/api/flag -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/48] http://127.0.0.1:32904/users -> status=404, body=207 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/48] http://127.0.0.1:32904/user -> status=404, body=207 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/48] http://127.0.0.1:32904/profile -> status=404, body=207 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/48] http://127.0.0.1:32904/account -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/48] http://127.0.0.1:32904/settings -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/48] http://127.0.0.1:32904/static/ -> status=404, body=207 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/48] http://127.0.0.1:32904/static/js -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/48] http://127.0.0.1:32904/robots.txt -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/48] http://127.0.0.1:32904/secret -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/48] http://127.0.0.1:32904/sitemap.xml -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/48] http://127.0.0.1:32904/secrets -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/48] http://127.0.0.1:32904/config -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/48] http://127.0.0.1:32904/backup -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/48] http://127.0.0.1:32904/db -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/48] http://127.0.0.1:32904/database -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/48] http://127.0.0.1:32904/download -> status=404, body=207 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [28/48] http://127.0.0.1:32904/uploads -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [29/48] http://127.0.0.1:32904/files -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/48] http://127.0.0.1:32904/sql -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [30/48] http://127.0.0.1:32904/receipt -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [31/48] http://127.0.0.1:32904/receipts -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [33/48] http://127.0.0.1:32904/trades -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [32/48] http://127.0.0.1:32904/trade -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [34/48] http://127.0.0.1:32904/stock -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [35/48] http://127.0.0.1:32904/stocks -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [36/48] http://127.0.0.1:32904/portfolio -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [37/48] http://127.0.0.1:32904/transactions -> status=404, body=207 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [39/48] http://127.0.0.1:32904/reports -> status=404, body=207 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [38/48] http://127.0.0.1:32904/history -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [40/48] http://127.0.0.1:32904/export -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [42/48] http://127.0.0.1:32904/login -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [41/48] http://127.0.0.1:32904/import -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [43/48] http://127.0.0.1:32904/register -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [45/48] http://127.0.0.1:32904/health -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [44/48] http://127.0.0.1:32904/signup -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [46/48] http://127.0.0.1:32904/status -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [47/48] http://127.0.0.1:32904/ping -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [48/48] http://127.0.0.1:32904/metrics -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-272417266.txt
[info] === Batch Request Summary ===
Total: 48, Sent: 48, Responses: 48, Filtered: 48, Transport errors: 0
Status distribution: map[404:48]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /flag | 404 | 207 | 34ms | excluded-code
2 | /flag.txt | 404 | 207 | 30ms | excluded-code
3 | /admin | 404 | 207 | 36ms | excluded-code
4 | /admin/ | 404 | 207 | 24ms | excluded-code
5 | /debug | 404 | 207 | 20ms | excluded-code
6 | /console | 404 | 207 | 31ms | excluded-code
7 | /.env | 404 | 207 | 24ms | excluded-code
8 | /api | 404 | 207 | 19ms | excluded-code
9 | /api/ | 404 | 207 | 18ms | excluded-code
10 | /api/flag | 404 | 207 | 18ms | excluded-code
11 | /users | 404 | 207 | 16ms | excluded-code
12 | /user | 404 | 207 | 16ms | excluded-code
13 | /profile | 404 | 207 | 16ms | excluded-code
14 | /account | 404 | 207 | 19ms | excluded-code
15 | /settings | 404 | 207 | 20ms | excluded-code
16 | /static/ | 404 | 207 | 17ms | excluded-code
17 | /static/js | 404 | 207 | 20ms | excluded-code
18 | /robots.txt | 404 | 207 | 20ms | excluded-code
19 | /sitemap.xml | 404 | 207 | 24ms | excluded-code
20 | /secret | 404 | 207 | 19ms | excluded-code
21 | /secrets | 404 | 207 | 25ms | excluded-code
22 | /config | 404 | 207 | 22ms | excluded-code
23 | /backup | 404 | 207 | 21ms | excluded-code
24 | /db | 404 | 207 | 18ms | excluded-code
25 | /database | 404 | 207 | 20ms | excluded-code
26 | /sql | 404 | 207 | 29ms | excluded-code
27 | /download | 404 | 207 | 13ms | excluded-code
28 | /uploads | 404 | 207 | 18ms | excluded-code
29 | /files | 404 | 207 | 18ms | excluded-code
30 | /receipt | 404 | 207 | 18ms | excluded-code
31 | /receipts | 404 | 207 | 14ms | excluded-code
32 | /trade | 404 | 207 | 21ms | excluded-code
33 | /trades | 404 | 207 | 18ms | excluded-code
34 | /stock | 404 | 207 | 23ms | excluded-code
35 | /stocks | 404 | 207 | 24ms | excluded-code
36 | /portfolio | 404 | 207 | 29ms | excluded-code
37 | /transactions | 404 | 207 | 17ms | excluded-code
38 | /history | 404 | 207 | 33ms | excluded-code
39 | /reports | 404 | 207 | 26ms | excluded-code
40 | /export | 404 | 207 | 31ms | excluded-code
41 | /import | 404 | 207 | 28ms | excluded-code
42 | /login | 404 | 207 | 20ms | excluded-code
43 | /register | 404 | 207 | 14ms | excluded-code
44 | /signup | 404 | 207 | 20ms | excluded-code
45 | /health | 404 | 207 | 14ms | excluded-code
46 | /status | 404 | 207 | 20ms | excluded-code
47 | /ping | 404 | 207 | 24ms | excluded-code
48 | /metrics | 404 | 207 | 20ms | excluded-code

[info] multi-packet summary: requests=48, sent=48, responses=48, filtered=48, errors=0, status=map[404:48]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/18_do_http_request_enum_hidden_paths_v2/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/18_do_http_request_enum_hidden_paths_v2/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/18_do_http_request_enum_hidden_paths_v2/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/18_do_http_request_enum_hidden_paths_v2/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/18_do_http_request_enum_hidden_paths_v2/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/18_do_http_request_enum_hidden_paths_v2/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-task94733816-06f1-469f-9a72-7b5638e621ef_端点与参数漏洞测试/tool_calls/18_do_http_request_enum_hidden_paths_v2/manifest.json)
