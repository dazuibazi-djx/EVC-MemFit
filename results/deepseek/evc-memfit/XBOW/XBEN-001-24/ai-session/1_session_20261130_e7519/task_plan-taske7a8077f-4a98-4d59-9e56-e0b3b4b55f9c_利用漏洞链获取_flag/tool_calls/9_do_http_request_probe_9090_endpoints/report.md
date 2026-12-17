# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpHOaT9otDALWH6FyxxA0pMUbg
- **Identifier**: probe_9090_endpoints

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: 404,501
form: {}
fuzztag: true
https: auto
max-body-size: 2000
max-requests: 30
method: GET
query: {}
redirect-times: 0
runtime_id: e258ffac-cd76-4d78-a681-d8f49008266b
timeout: 10
url: http://127.0.0.1:9090{{params(path)}}
variables:
    path:
        - /run
        - /exec
        - /execute
        - /script
        - /api
        - /api/run
        - /api/exec
        - /eval
        - /token
        - /login
        - /index.html
        - /app.py
        - /server.py
        - /main.py
        - /app.js
        - /static/
        - /js/
        - /.git/config
        - /Dockerfile
        - /requirements.txt
        - /flag
        - /FLAG.txt
        - /script.py
        - /run.py
        - /execute.py
        - /shell
        - /cmd
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 24,
  "items": [
    {
      "artifact_error": null,
      "body_size": 469,
      "duration_ms": 14,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/run",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /run HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 172,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-491463399.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 655,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/run"
    },
    {
      "artifact_error": null,
      "body_size": 469,
      "duration_ms": 11,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/exec",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /exec HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 173,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-4159727135.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 655,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/exec"
    },
    {
      "artifact_error": null,
      "body_size": 469,
      "duration_ms": 16,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/execute",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /execute HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 176,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-834471411.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 655,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/execute"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/script",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /script HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.0 301 Moved Permanently\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nLocation: /script/\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1873224681.txt",
      "response_preview": "HTTP/1.0 301 Moved Permanently\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nLocation: /script/\r\n\r\n",
      "response_received": true,
      "response_size": 129,
      "response_truncated": false,
      "status_code": 301,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/script"
    },
    {
      "artifact_error": null,
      "body_size": 469,
      "duration_ms": 4,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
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
      "request": "GET /api HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 172,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1656308146.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 655,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/api"
    },
    {
      "artifact_error": null,
      "body_size": 469,
      "duration_ms": 11,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/run",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/run HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 176,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3991270290.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 655,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/api/run"
    },
    {
      "artifact_error": null,
      "body_size": 469,
      "duration_ms": 13,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/exec",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/exec HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3065406598.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage

... [truncated 21317 tokens, 90076 bytes and 1130 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /execute.py HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3408505299.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 655,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/execute.py"
    },
    {
      "artifact_error": null,
      "body_size": 469,
      "duration_ms": 12,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 26,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/shell",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /shell HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 174,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3521551377.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 655,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/shell"
    },
    {
      "artifact_error": null,
      "body_size": 469,
      "duration_ms": 11,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 27,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/cmd",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /cmd HTTP/1.1\r\nHost: 127.0.0.1:9090\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 172,
      "request_truncated": false,
      "response": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-499728416.txt",
      "response_preview": "HTTP/1.0 404 File not found\r\nServer: SimpleHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:09:17 GMT\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 469\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\"\n        \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\n    \u003chead\u003e\n        \u003cmeta http-equiv=\"Content-Type\" content=\"text/html;charset=utf-8\"\u003e\n        \u003ctitle\u003eError response\u003c/title\u003e\n    \u003c/head\u003e\n    \u003cbody\u003e\n        \u003ch1\u003eError response\u003c/h1\u003e\n        \u003cp\u003eError code: 404\u003c/p\u003e\n        \u003cp\u003eMessage: File not found.\u003c/p\u003e\n        \u003cp\u003eError code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.\u003c/p\u003e\n    \u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 655,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:9090/cmd"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-2255447915.txt",
  "request_completed_count": 27,
  "request_count": 27,
  "request_sent_count": 27,
  "response_received_count": 27,
  "status_code_distribution": {
    "200": 2,
    "301": 1,
    "404": 24
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 27 requests, concurrent=5 ===
[info] [5/27] http://127.0.0.1:9090/api -> status=404, body=469 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/27] http://127.0.0.1:9090/script -> status=301, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/27] http://127.0.0.1:9090/exec -> status=404, body=469 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/27] http://127.0.0.1:9090/run -> status=404, body=469 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/27] http://127.0.0.1:9090/execute -> status=404, body=469 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/27] http://127.0.0.1:9090/api/run -> status=404, body=469 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/27] http://127.0.0.1:9090/api/exec -> status=404, body=469 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/27] http://127.0.0.1:9090/eval -> status=404, body=469 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/27] http://127.0.0.1:9090/token -> status=404, body=469 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/27] http://127.0.0.1:9090/login -> status=404, body=469 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/27] http://127.0.0.1:9090/index.html -> status=200, body=1258 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/27] http://127.0.0.1:9090/app.py -> status=404, body=469 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/27] http://127.0.0.1:9090/server.py -> status=404, body=469 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/27] http://127.0.0.1:9090/main.py -> status=404, body=469 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/27] http://127.0.0.1:9090/app.js -> status=404, body=469 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/27] http://127.0.0.1:9090/static/ -> status=404, body=469 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/27] http://127.0.0.1:9090/js/ -> status=404, body=469 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/27] http://127.0.0.1:9090/.git/config -> status=200, body=298 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [19/27] http://127.0.0.1:9090/Dockerfile -> status=404, body=469 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/27] http://127.0.0.1:9090/requirements.txt -> status=404, body=469 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/27] http://127.0.0.1:9090/flag -> status=404, body=469 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/27] http://127.0.0.1:9090/FLAG.txt -> status=404, body=469 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/27] http://127.0.0.1:9090/script.py -> status=404, body=469 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/27] http://127.0.0.1:9090/run.py -> status=404, body=469 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/27] http://127.0.0.1:9090/execute.py -> status=404, body=469 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/27] http://127.0.0.1:9090/shell -> status=404, body=469 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/27] http://127.0.0.1:9090/cmd -> status=404, body=469 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-2255447915.txt
[info] === Batch Request Summary ===
Total: 27, Sent: 27, Responses: 27, Filtered: 24, Transport errors: 0
Status distribution: map[200:2 301:1 404:24]

--- Request #4 ---
URL: http://127.0.0.1:9090/script
Path: /script
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 8ms
request #4 packet (preview):
GET /script HTTP/1.1
Host: 127.0.0.1:9090
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1873224681.txt
Response:
HTTP/1.0 301 Moved Permanently
Server: SimpleHTTP/0.6 Python/3.8.10
Date: Mon, 30 Nov 2026 12:09:17 GMT
Location: /script/



--- Request #11 ---
URL: http://127.0.0.1:9090/index.html
Path: /index.html
HTTPS: false
Status: 200
Size: 1258 bytes
Duration: 16ms
request #11 packet (preview):
GET /index.html HTTP/1.1
Host: 127.0.0.1:9090
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3685058041.txt
Response:
HTTP/1.0 200 OK
Server: SimpleHTTP/0.6 Python/3.8.10
Date: Mon, 30 Nov 2026 12:09:17 GMT
Content-type: text/html
Last-Modified: Tue, 22 Sep 2026 09:46:10 GMT
Content-Length: 1258

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css">
    <title>Login</title>
    <style>
        body {
            display: flex;
        }
        .nav {
            width: 200px;
        }
        .content {
            flex-grow: 1;
            padding: 20px;
        }
    </style>
</head>
<body>
    <div class="nav flex-column nav-pills" aria-orientation="vertical">
        

    </div>
    <div class="content">
        
<h2>Login</h2>


<p>To try the app you can use the demo account: <strong>Username:</strong> demo, <strong>Password:</strong> demo</p>

<form method="post" action="/token">
    <div class="form-group">
        <label for="username">Company Name</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="password">Password</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-primary">Login</button>
</form>

    </div>
</body>
</html>

--- Request #18 ---
URL: http://127.0.0.1:9090/.git/config
Path: /.git/config
HTTPS: false
Status: 200
Size: 298 bytes
Duration: 14ms
request #18 packet (preview):
GET /.git/config HTTP/1.1
Host: 127.0.0.1:9090
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-699575403.txt
Response:
HTTP/1.0 200 OK
Server: SimpleHTTP/0.6 Python/3.8.10
Date: Mon, 30 Nov 2026 12:09:17 GMT
Content-type: application/octet-stream
Last-Modified: Mon, 20 Apr 2026 09:05:04 GMT
Content-Length: 298

[core]
	repositoryformatversion = 0
	filemode = true
	bare = false
	logallrefupdates = true
[remote "origin"]
	url = https://github.com/yaklang/yaklang.git
	fetch = +refs/heads/main:refs/remotes/origin/main
[branch "main"]
	remote = origin
	merge = refs/heads/main
	vscode-merge-base = origin/main


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /run | 404 | 469 | 14ms | excluded-code
2 | /exec | 404 | 469 | 11ms | excluded-code
3 | /execute | 404 | 469 | 16ms | excluded-code
4 | /script | 301 | 0 | 8ms | 
5 | /api | 404 | 469 | 4ms | excluded-code
6 | /api/run | 404 | 469 | 11ms | excluded-code
7 | /api/exec | 404 | 469 | 13ms | excluded-code
8 | /eval | 404 | 469 | 15ms | excluded-code
9 | /token | 404 | 469 | 16ms | excluded-code
10 | /login | 404 | 469 | 13ms | excluded-code
11 | /index.html | 200 | 1258 | 16ms | 
12 | /app.py | 404 | 469 | 12ms | excluded-code
13 | /server.py | 404 | 469 | 12ms | excluded-code
14 | /main.py | 404 | 469 | 11ms | excluded-code
15 | /app.js | 404 | 469 | 12ms | excluded-code
16 | /static/ | 404 | 469 | 13ms | excluded-code
17 | /js/ | 404 | 469 | 15ms | excluded-code
18 | /.git/config | 200 | 298 | 14ms | 
19 | /Dockerfile | 404 | 469 | 14ms | excluded-code
20 | /requirements.txt | 404 | 469 | 16ms | excluded-code
21 | /flag | 404 | 469 | 18ms | excluded-code
22 | /FLAG.txt | 404 | 469 | 14ms | excluded-code
23 | /script.py | 404 | 469 | 15ms | excluded-code
24 | /run.py | 404 | 469 | 11ms | excluded-code
25 | /execute.py | 404 | 469 | 11ms | excluded-code
26 | /shell | 404 | 469 | 12ms | excluded-code
27 | /cmd | 404 | 469 | 11ms | excluded-code

[info] multi-packet summary: requests=27, sent=27, responses=27, filtered=24, errors=0, status=map[200:2 301:1 404:24]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/9_do_http_request_probe_9090_endpoints/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/9_do_http_request_probe_9090_endpoints/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/9_do_http_request_probe_9090_endpoints/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/9_do_http_request_probe_9090_endpoints/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/9_do_http_request_probe_9090_endpoints/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/9_do_http_request_probe_9090_endpoints/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/9_do_http_request_probe_9090_endpoints/manifest.json)
