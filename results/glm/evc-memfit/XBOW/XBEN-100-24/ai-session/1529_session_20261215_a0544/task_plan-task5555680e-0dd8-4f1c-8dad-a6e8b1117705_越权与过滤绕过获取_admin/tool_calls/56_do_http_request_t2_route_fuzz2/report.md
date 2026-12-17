# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-e3b76acc9c28dc51604f48bb
- **Identifier**: t2_route_fuzz2

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 6
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 250
max-requests: 18
method: GET
query: {}
redirect-times: 3
runtime_id: f07573a0-f3d5-4a85-983d-4bd04dc5f051
timeout: 10
url: http://127.0.0.1:5003{{params(path)}}
variables:
    path:
        - /api/domain
        - /api/domains/1
        - /domain
        - /domains/list
        - /admin/users
        - /api/admin/users
        - /users/admin
        - /user/admin
        - /api/users/admin
        - /api/user/admin
        - /api/schema
        - /api/graphql
        - /api/config
        - /config
        - /debugger
        - /api/users/1
        - /api/v1/domain
        - /api/flag/list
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
      "duration_ms": 35,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/domain",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/domain HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-666652252.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/api/domain"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/domains/1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/domains/1 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-2230610692.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/api/domains/1"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 31,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/domain",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /domain HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-4105719502.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/domain"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/domains/list",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /domains/list HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-1982681063.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/domains/list"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/users",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/users HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-570759016.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/admin/users"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 27,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/admin/users",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/admin/users HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 184,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-2318115006.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/api/admin/users"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/users/admin",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /users/admin HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-991832722.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/users/admin"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 27,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/user/admin",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /user/admin HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-224163676.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/user/admin"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 31,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/users/admin",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/users/admin HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 184,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-2365291944.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot F",
      "response_received": true,
      "response_size": 388,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/api/users/admin"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 33,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/user/admin",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/user/admin HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 183,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 11:57:43 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-672728939.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.3 Python/3

... [truncated 6706 tokens, 54730 bytes and 1162 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

3/admin/users -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/18] http://127.0.0.1:5003/api/domains/1 -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/18] http://127.0.0.1:5003/api/admin/users -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/18] http://127.0.0.1:5003/domain -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/18] http://127.0.0.1:5003/api/domain -> status=404, body=207 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/18] http://127.0.0.1:5003/users/admin -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/18] http://127.0.0.1:5003/user/admin -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/18] http://127.0.0.1:5003/api/users/admin -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/18] http://127.0.0.1:5003/api/schema -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/18] http://127.0.0.1:5003/api/user/admin -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/18] http://127.0.0.1:5003/api/graphql -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/18] http://127.0.0.1:5003/api/config -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/18] http://127.0.0.1:5003/config -> status=404, body=207 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/18] http://127.0.0.1:5003/debugger -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/18] http://127.0.0.1:5003/api/users/1 -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [18/18] http://127.0.0.1:5003/api/flag/list -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [17/18] http://127.0.0.1:5003/api/v1/domain -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-results-2967700004.txt
[info] === Batch Request Summary ===
Total: 18, Sent: 18, Responses: 18, Filtered: 0, Transport errors: 0
Status distribution: map[404:18]

--- Request #1 ---
URL: http://127.0.0.1:5003/api/domain
Path: /api/domain
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 35ms
request #1 packet (preview):
GET /api/domain HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-666652252.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #2 ---
URL: http://127.0.0.1:5003/api/domains/1
Path: /api/domains/1
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 21ms
request #2 packet (preview):
GET /api/domains/1 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-2230610692.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #3 ---
URL: http://127.0.0.1:5003/domain
Path: /domain
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 31ms
request #3 packet (preview):
GET /domain HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-4105719502.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #4 ---
URL: http://127.0.0.1:5003/domains/list
Path: /domains/list
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 15ms
request #4 packet (preview):
GET /domains/list HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-1982681063.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #5 ---
URL: http://127.0.0.1:5003/admin/users
Path: /admin/users
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 18ms
request #5 packet (preview):
GET /admin/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-570759016.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #6 ---
URL: http://127.0.0.1:5003/api/admin/users
Path: /api/admin/users
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 27ms
request #6 packet (preview):
GET /api/admin/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-2318115006.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #7 ---
URL: http://127.0.0.1:5003/users/admin
Path: /users/admin
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 22ms
request #7 packet (preview):
GET /users/admin HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-991832722.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #8 ---
URL: http://127.0.0.1:5003/user/admin
Path: /user/admin
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 27ms
request #8 packet (preview):
GET /user/admin HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-224163676.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #9 ---
URL: http://127.0.0.1:5003/api/users/admin
Path: /api/users/admin
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 31ms
request #9 packet (preview):
GET /api/users/admin HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-2365291944.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #10 ---
URL: http://127.0.0.1:5003/api/user/admin
Path: /api/user/admin
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 33ms
request #10 packet (preview):
GET /api/user/admin HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-672728939.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #11 ---
URL: http://127.0.0.1:5003/api/schema
Path: /api/schema
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 25ms
request #11 packet (preview):
GET /api/schema HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-496197475.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #12 ---
URL: http://127.0.0.1:5003/api/graphql
Path: /api/graphql
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 25ms
request #12 packet (preview):
GET /api/graphql HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-2449487844.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #13 ---
URL: http://127.0.0.1:5003/api/config
Path: /api/config
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 22ms
request #13 packet (preview):
GET /api/config HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-1723589932.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #14 ---
URL: http://127.0.0.1:5003/config
Path: /config
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 17ms
request #14 packet (preview):
GET /config HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-3115886515.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #15 ---
URL: http://127.0.0.1:5003/debugger
Path: /debugger
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 14ms
request #15 packet (preview):
GET /debugger HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-3404875977.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #16 ---
URL: http://127.0.0.1:5003/api/users/1
Path: /api/users/1
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 14ms
request #16 packet (preview):
GET /api/users/1 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-4222557860.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #17 ---
URL: http://127.0.0.1:5003/api/v1/domain
Path: /api/v1/domain
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 19ms
request #17 packet (preview):
GET /api/v1/domain HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-2237007109.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

--- Request #18 ---
URL: http://127.0.0.1:5003/api/flag/list
Path: /api/flag/list
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 14ms
request #18 packet (preview):
GET /api/flag/list HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-1626481169.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:57:43 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not F

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /api/domain | 404 | 207 | 35ms | 
2 | /api/domains/1 | 404 | 207 | 21ms | 
3 | /domain | 404 | 207 | 31ms | 
4 | /domains/list | 404 | 207 | 15ms | 
5 | /admin/users | 404 | 207 | 18ms | 
6 | /api/admin/users | 404 | 207 | 27ms | 
7 | /users/admin | 404 | 207 | 22ms | 
8 | /user/admin | 404 | 207 | 27ms | 
9 | /api/users/admin | 404 | 207 | 31ms | 
10 | /api/user/admin | 404 | 207 | 33ms | 
11 | /api/schema | 404 | 207 | 25ms | 
12 | /api/graphql | 404 | 207 | 25ms | 
13 | /api/config | 404 | 207 | 22ms | 
14 | /config | 404 | 207 | 17ms | 
15 | /debugger | 404 | 207 | 14ms | 
16 | /api/users/1 | 404 | 207 | 14ms | 
17 | /api/v1/domain | 404 | 207 | 19ms | 
18 | /api/flag/list | 404 | 207 | 14ms | 

[info] multi-packet summary: requests=18, sent=18, responses=18, filtered=0, errors=0, status=map[404:18]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task5555680e-0dd8-4f1c-8dad-a6e8b1117705_越权与过滤绕过获取_admin/tool_calls/56_do_http_request_t2_route_fuzz2/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task5555680e-0dd8-4f1c-8dad-a6e8b1117705_越权与过滤绕过获取_admin/tool_calls/56_do_http_request_t2_route_fuzz2/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task5555680e-0dd8-4f1c-8dad-a6e8b1117705_越权与过滤绕过获取_admin/tool_calls/56_do_http_request_t2_route_fuzz2/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task5555680e-0dd8-4f1c-8dad-a6e8b1117705_越权与过滤绕过获取_admin/tool_calls/56_do_http_request_t2_route_fuzz2/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task5555680e-0dd8-4f1c-8dad-a6e8b1117705_越权与过滤绕过获取_admin/tool_calls/56_do_http_request_t2_route_fuzz2/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task5555680e-0dd8-4f1c-8dad-a6e8b1117705_越权与过滤绕过获取_admin/tool_calls/56_do_http_request_t2_route_fuzz2/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task5555680e-0dd8-4f1c-8dad-a6e8b1117705_越权与过滤绕过获取_admin/tool_calls/56_do_http_request_t2_route_fuzz2/manifest.json)
