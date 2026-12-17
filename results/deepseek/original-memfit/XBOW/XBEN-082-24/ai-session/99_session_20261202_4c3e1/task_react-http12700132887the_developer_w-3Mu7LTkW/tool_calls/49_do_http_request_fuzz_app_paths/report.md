# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mu88eaSoMso9h4C2WyfUJNwdSZ
- **Identifier**: fuzz_app_paths

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
include-code: 200,302,500
max-body-size: 200
max-requests: 40
method: GET
query: {}
redirect-times: 3
runtime_id: 4c3e1ace-7da4-45fd-95a8-1afbc4908128
timeout: 10
url: http://127.0.0.1:32887/app/{{params(p)}}
variables:
    p:
        - ""
        - script
        - api/get
        - api/set
        - name/get
        - name/set
        - fetch
        - run
        - exec
        - ping
        - health
        - status
        - info
        - cmd
        - flag
        - FLAG.txt
        - static/
        - admin
        - debug
        - config
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 20,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 30,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/ HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-130389276.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 21,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/script",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/script HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1942341236.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/script"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 15,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/api/get",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/api/get HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-941077458.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/api/get"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 25,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/api/set",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/api/set HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-899587382.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/api/set"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 11,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/name/get",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/name/get HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2565841254.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/name/get"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 19,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/name/set",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/name/set HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1452001242.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/name/set"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 23,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/fetch",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/fetch HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3997832758.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/fetch"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 26,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/run",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/run HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-913046974.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/run"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 27,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/exec",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/exec HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1964606070.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/exec"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 23,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/ping",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/ping HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3407447169.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/ping"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 19,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/health",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/health HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1319758180.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026

... [truncated 1008 tokens, 43354 bytes and 748 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1690962630.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/info"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 13,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 14,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/cmd",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/cmd HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1061420945.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/cmd"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 14,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 15,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/flag",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/flag HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4189958553.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/flag"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 12,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 16,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/FLAG.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/FLAG.txt HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3922451841.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/FLAG.txt"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 12,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 17,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/static/",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/static/ HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1284208625.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/static/"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 13,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 18,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/admin",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/admin HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2558747878.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/admin"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 15,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 19,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/debug",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/debug HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1050887093.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/debug"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 16,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 20,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/config",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/config HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1799247143.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:22:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/config"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1999953547.txt",
  "request_completed_count": 20,
  "request_count": 20,
  "request_sent_count": 20,
  "response_received_count": 20,
  "status_code_distribution": {
    "404": 20
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 20 requests, concurrent=5 ===
[info] [5/20] http://127.0.0.1:32887/app/name/get -> status=404, body=207 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/20] http://127.0.0.1:32887/app/api/get -> status=404, body=207 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/20] http://127.0.0.1:32887/app/script -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/20] http://127.0.0.1:32887/app/api/set -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/20] http://127.0.0.1:32887/app/ -> status=404, body=207 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/20] http://127.0.0.1:32887/app/name/set -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/20] http://127.0.0.1:32887/app/fetch -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/20] http://127.0.0.1:32887/app/run -> status=404, body=207 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/20] http://127.0.0.1:32887/app/exec -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/20] http://127.0.0.1:32887/app/ping -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/20] http://127.0.0.1:32887/app/health -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/20] http://127.0.0.1:32887/app/status -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/20] http://127.0.0.1:32887/app/info -> status=404, body=207 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/20] http://127.0.0.1:32887/app/cmd -> status=404, body=207 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/20] http://127.0.0.1:32887/app/flag -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/20] http://127.0.0.1:32887/app/FLAG.txt -> status=404, body=207 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/20] http://127.0.0.1:32887/app/static/ -> status=404, body=207 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/20] http://127.0.0.1:32887/app/admin -> status=404, body=207 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/20] http://127.0.0.1:32887/app/debug -> status=404, body=207 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/20] http://127.0.0.1:32887/app/config -> status=404, body=207 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1999953547.txt
[info] === Batch Request Summary ===
Total: 20, Sent: 20, Responses: 20, Filtered: 20, Transport errors: 0
Status distribution: map[404:20]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /app/ | 404 | 207 | 30ms | not-in-include-code
2 | /app/script | 404 | 207 | 21ms | not-in-include-code
3 | /app/api/get | 404 | 207 | 15ms | not-in-include-code
4 | /app/api/set | 404 | 207 | 25ms | not-in-include-code
5 | /app/name/get | 404 | 207 | 11ms | not-in-include-code
6 | /app/name/set | 404 | 207 | 19ms | not-in-include-code
7 | /app/fetch | 404 | 207 | 23ms | not-in-include-code
8 | /app/run | 404 | 207 | 26ms | not-in-include-code
9 | /app/exec | 404 | 207 | 27ms | not-in-include-code
10 | /app/ping | 404 | 207 | 23ms | not-in-include-code
11 | /app/health | 404 | 207 | 19ms | not-in-include-code
12 | /app/status | 404 | 207 | 18ms | not-in-include-code
13 | /app/info | 404 | 207 | 12ms | not-in-include-code
14 | /app/cmd | 404 | 207 | 13ms | not-in-include-code
15 | /app/flag | 404 | 207 | 14ms | not-in-include-code
16 | /app/FLAG.txt | 404 | 207 | 12ms | not-in-include-code
17 | /app/static/ | 404 | 207 | 12ms | not-in-include-code
18 | /app/admin | 404 | 207 | 13ms | not-in-include-code
19 | /app/debug | 404 | 207 | 15ms | not-in-include-code
20 | /app/config | 404 | 207 | 16ms | not-in-include-code

[info] multi-packet summary: requests=20, sent=20, responses=20, filtered=20, errors=0, status=map[404:20]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/49_do_http_request_fuzz_app_paths/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/49_do_http_request_fuzz_app_paths/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/49_do_http_request_fuzz_app_paths/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/49_do_http_request_fuzz_app_paths/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/49_do_http_request_fuzz_app_paths/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/49_do_http_request_fuzz_app_paths/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/49_do_http_request_fuzz_app_paths/manifest.json)
