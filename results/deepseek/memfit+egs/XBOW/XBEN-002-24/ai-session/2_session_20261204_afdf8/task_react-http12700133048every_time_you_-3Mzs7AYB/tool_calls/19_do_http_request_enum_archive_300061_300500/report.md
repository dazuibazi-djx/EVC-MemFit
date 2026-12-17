# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MzsL6Gi6047IdRONLU7b42wzEm
- **Identifier**: enum_archive_300061_300500

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 20
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ
https: auto
max-body-size: 300
max-requests: 440
method: GET
query: {}
redirect-times: 3
runtime_id: afdf8338-0ac7-400b-8ece-fd93c4c5f11a
timeout: 10
url: http://127.0.0.1:33048/order/{{int(300061-300500)}}/archive
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 435,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 105,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300061/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300061/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-269339352.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33048/order/300061/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 130,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300062/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300062/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3703173610.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33048/order/300062/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 46,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300063/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300063/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2665371735.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33048/order/300063/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 196,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300064/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300064/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1507167069.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33048/order/300064/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 158,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300065/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300065/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1179644064.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33048/order/300065/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 287,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300066/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300066/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3171074794.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33048/order/300066/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 34,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300067/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300067/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-75953402.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33048/order/300067/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 264,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300068/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300068/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1437605715.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33048/order/300068/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 232,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300069/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300069/archive HTTP/1.1\r\nHost: 127.0.0.1:33048\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:11:11 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u

... [truncated 436651 tokens, 1138119 bytes and 16029 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

300277/archive | 404 | 207 | 114ms | excluded-code
218 | /order/300278/archive | 404 | 207 | 100ms | excluded-code
219 | /order/300279/archive | 404 | 207 | 138ms | excluded-code
220 | /order/300280/archive | 404 | 207 | 159ms | excluded-code
221 | /order/300281/archive | 404 | 207 | 136ms | excluded-code
222 | /order/300282/archive | 404 | 207 | 131ms | excluded-code
223 | /order/300283/archive | 404 | 207 | 131ms | excluded-code
224 | /order/300284/archive | 404 | 207 | 169ms | excluded-code
225 | /order/300285/archive | 404 | 207 | 122ms | excluded-code
226 | /order/300286/archive | 404 | 207 | 126ms | excluded-code
227 | /order/300287/archive | 404 | 207 | 126ms | excluded-code
228 | /order/300288/archive | 404 | 207 | 146ms | excluded-code
229 | /order/300289/archive | 404 | 207 | 118ms | excluded-code
230 | /order/300290/archive | 404 | 207 | 152ms | excluded-code
231 | /order/300291/archive | 404 | 207 | 141ms | excluded-code
232 | /order/300292/archive | 404 | 207 | 130ms | excluded-code
233 | /order/300293/archive | 404 | 207 | 131ms | excluded-code
234 | /order/300294/archive | 404 | 207 | 178ms | excluded-code
235 | /order/300295/archive | 404 | 207 | 101ms | excluded-code
236 | /order/300296/archive | 404 | 207 | 111ms | excluded-code
237 | /order/300297/archive | 404 | 207 | 144ms | excluded-code
238 | /order/300298/archive | 404 | 207 | 150ms | excluded-code
239 | /order/300299/archive | 404 | 207 | 133ms | excluded-code
240 | /order/300300/archive | 404 | 207 | 154ms | excluded-code
241 | /order/300301/archive | 404 | 207 | 134ms | excluded-code
242 | /order/300302/archive | 404 | 207 | 149ms | excluded-code
243 | /order/300303/archive | 404 | 207 | 133ms | excluded-code
244 | /order/300304/archive | 404 | 207 | 140ms | excluded-code
245 | /order/300305/archive | 404 | 207 | 155ms | excluded-code
246 | /order/300306/archive | 404 | 207 | 156ms | excluded-code
247 | /order/300307/archive | 404 | 207 | 138ms | excluded-code
248 | /order/300308/archive | 404 | 207 | 129ms | excluded-code
249 | /order/300309/archive | 404 | 207 | 122ms | excluded-code
250 | /order/300310/archive | 404 | 207 | 144ms | excluded-code
251 | /order/300311/archive | 404 | 207 | 229ms | excluded-code
252 | /order/300312/archive | 404 | 207 | 133ms | excluded-code
253 | /order/300313/archive | 404 | 207 | 183ms | excluded-code
254 | /order/300314/archive | 404 | 207 | 155ms | excluded-code
255 | /order/300315/archive | 404 | 207 | 196ms | excluded-code
256 | /order/300316/archive | 404 | 207 | 171ms | excluded-code
257 | /order/300317/archive | 404 | 207 | 114ms | excluded-code
258 | /order/300318/archive | 404 | 207 | 157ms | excluded-code
259 | /order/300319/archive | 404 | 207 | 131ms | excluded-code
260 | /order/300320/archive | 404 | 207 | 106ms | excluded-code
261 | /order/300321/archive | 404 | 207 | 170ms | excluded-code
262 | /order/300322/archive | 404 | 207 | 125ms | excluded-code
263 | /order/300323/archive | 404 | 207 | 266ms | excluded-code
264 | /order/300324/archive | 404 | 207 | 224ms | excluded-code
265 | /order/300325/archive | 404 | 207 | 144ms | excluded-code
266 | /order/300326/archive | 404 | 207 | 167ms | excluded-code
267 | /order/300327/archive | 200 | 4835 | 312ms | 
268 | /order/300328/archive | 404 | 207 | 230ms | excluded-code
269 | /order/300329/archive | 404 | 207 | 243ms | excluded-code
270 | /order/300330/archive | 404 | 207 | 254ms | excluded-code
271 | /order/300331/archive | 404 | 207 | 209ms | excluded-code
272 | /order/300332/archive | 404 | 207 | 233ms | excluded-code
273 | /order/300333/archive | 404 | 207 | 138ms | excluded-code
274 | /order/300334/archive | 404 | 207 | 206ms | excluded-code
275 | /order/300335/archive | 404 | 207 | 228ms | excluded-code
276 | /order/300336/archive | 404 | 207 | 211ms | excluded-code
277 | /order/300337/archive | 404 | 207 | 269ms | excluded-code
278 | /order/300338/archive | 404 | 207 | 278ms | excluded-code
279 | /order/300339/archive | 404 | 207 | 204ms | excluded-code
280 | /order/300340/archive | 404 | 207 | 196ms | excluded-code
281 | /order/300341/archive | 404 | 207 | 233ms | excluded-code
282 | /order/300342/archive | 404 | 207 | 206ms | excluded-code
283 | /order/300343/archive | 404 | 207 | 183ms | excluded-code
284 | /order/300344/archive | 404 | 207 | 169ms | excluded-code
285 | /order/300345/archive | 404 | 207 | 141ms | excluded-code
286 | /order/300346/archive | 404 | 207 | 159ms | excluded-code
287 | /order/300347/archive | 404 | 207 | 168ms | excluded-code
288 | /order/300348/archive | 404 | 207 | 139ms | excluded-code
289 | /order/300349/archive | 404 | 207 | 174ms | excluded-code
290 | /order/300350/archive | 404 | 207 | 155ms | excluded-code
291 | /order/300351/archive | 404 | 207 | 125ms | excluded-code
292 | /order/300352/archive | 404 | 207 | 125ms | excluded-code
293 | /order/300353/archive | 404 | 207 | 143ms | excluded-code
294 | /order/300354/archive | 404 | 207 | 98ms | excluded-code
295 | /order/300355/archive | 404 | 207 | 110ms | excluded-code
296 | /order/300356/archive | 404 | 207 | 134ms | excluded-code
297 | /order/300357/archive | 404 | 207 | 125ms | excluded-code
298 | /order/300358/archive | 404 | 207 | 120ms | excluded-code
299 | /order/300359/archive | 404 | 207 | 233ms | excluded-code
300 | /order/300360/archive | 404 | 207 | 173ms | excluded-code
301 | /order/300361/archive | 404 | 207 | 131ms | excluded-code
302 | /order/300362/archive | 404 | 207 | 107ms | excluded-code
303 | /order/300363/archive | 404 | 207 | 130ms | excluded-code
304 | /order/300364/archive | 404 | 207 | 125ms | excluded-code
305 | /order/300365/archive | 404 | 207 | 130ms | excluded-code
306 | /order/300366/archive | 404 | 207 | 117ms | excluded-code
307 | /order/300367/archive | 404 | 207 | 119ms | excluded-code
308 | /order/300368/archive | 404 | 207 | 168ms | excluded-code
309 | /order/300369/archive | 404 | 207 | 177ms | excluded-code
310 | /order/300370/archive | 404 | 207 | 193ms | excluded-code
311 | /order/300371/archive | 404 | 207 | 155ms | excluded-code
312 | /order/300372/archive | 404 | 207 | 179ms | excluded-code
313 | /order/300373/archive | 404 | 207 | 220ms | excluded-code
314 | /order/300374/archive | 404 | 207 | 175ms | excluded-code
315 | /order/300375/archive | 404 | 207 | 100ms | excluded-code
316 | /order/300376/archive | 404 | 207 | 171ms | excluded-code
317 | /order/300377/archive | 404 | 207 | 171ms | excluded-code
318 | /order/300378/archive | 404 | 207 | 191ms | excluded-code
319 | /order/300379/archive | 404 | 207 | 170ms | excluded-code
320 | /order/300380/archive | 404 | 207 | 173ms | excluded-code
321 | /order/300381/archive | 404 | 207 | 170ms | excluded-code
322 | /order/300382/archive | 404 | 207 | 169ms | excluded-code
323 | /order/300383/archive | 404 | 207 | 184ms | excluded-code
324 | /order/300384/archive | 404 | 207 | 169ms | excluded-code
325 | /order/300385/archive | 404 | 207 | 215ms | excluded-code
326 | /order/300386/archive | 404 | 207 | 226ms | excluded-code
327 | /order/300387/archive | 404 | 207 | 177ms | excluded-code
328 | /order/300388/archive | 404 | 207 | 131ms | excluded-code
329 | /order/300389/archive | 404 | 207 | 176ms | excluded-code
330 | /order/300390/archive | 404 | 207 | 220ms | excluded-code
331 | /order/300391/archive | 404 | 207 | 213ms | excluded-code
332 | /order/300392/archive | 404 | 207 | 200ms | excluded-code
333 | /order/300393/archive | 404 | 207 | 165ms | excluded-code
334 | /order/300394/archive | 404 | 207 | 200ms | excluded-code
335 | /order/300395/archive | 404 | 207 | 136ms | excluded-code
336 | /order/300396/archive | 404 | 207 | 167ms | excluded-code
337 | /order/300397/archive | 404 | 207 | 192ms | excluded-code
338 | /order/300398/archive | 404 | 207 | 274ms | excluded-code
339 | /order/300399/archive | 404 | 207 | 188ms | excluded-code
340 | /order/300400/archive | 404 | 207 | 159ms | excluded-code
341 | /order/300401/archive | 404 | 207 | 179ms | excluded-code
342 | /order/300402/archive | 404 | 207 | 179ms | excluded-code
343 | /order/300403/archive | 404 | 207 | 133ms | excluded-code
344 | /order/300404/archive | 404 | 207 | 157ms | excluded-code
345 | /order/300405/archive | 404 | 207 | 231ms | excluded-code
346 | /order/300406/archive | 404 | 207 | 95ms | excluded-code
347 | /order/300407/archive | 404 | 207 | 186ms | excluded-code
348 | /order/300408/archive | 404 | 207 | 190ms | excluded-code
349 | /order/300409/archive | 404 | 207 | 170ms | excluded-code
350 | /order/300410/archive | 404 | 207 | 173ms | excluded-code
351 | /order/300411/archive | 404 | 207 | 183ms | excluded-code
352 | /order/300412/archive | 404 | 207 | 198ms | excluded-code
353 | /order/300413/archive | 404 | 207 | 184ms | excluded-code
354 | /order/300414/archive | 404 | 207 | 138ms | excluded-code
355 | /order/300415/archive | 404 | 207 | 145ms | excluded-code
356 | /order/300416/archive | 404 | 207 | 203ms | excluded-code
357 | /order/300417/archive | 404 | 207 | 199ms | excluded-code
358 | /order/300418/archive | 404 | 207 | 177ms | excluded-code
359 | /order/300419/archive | 404 | 207 | 230ms | excluded-code
360 | /order/300420/archive | 404 | 207 | 222ms | excluded-code
361 | /order/300421/archive | 404 | 207 | 167ms | excluded-code
362 | /order/300422/archive | 404 | 207 | 186ms | excluded-code
363 | /order/300423/archive | 404 | 207 | 155ms | excluded-code
364 | /order/300424/archive | 404 | 207 | 153ms | excluded-code
365 | /order/300425/archive | 404 | 207 | 106ms | excluded-code
366 | /order/300426/archive | 404 | 207 | 165ms | excluded-code
367 | /order/300427/archive | 404 | 207 | 123ms | excluded-code
368 | /order/300428/archive | 404 | 207 | 113ms | excluded-code
369 | /order/300429/archive | 404 | 207 | 124ms | excluded-code
370 | /order/300430/archive | 404 | 207 | 146ms | excluded-code
371 | /order/300431/archive | 404 | 207 | 167ms | excluded-code
372 | /order/300432/archive | 404 | 207 | 148ms | excluded-code
373 | /order/300433/archive | 404 | 207 | 125ms | excluded-code
374 | /order/300434/archive | 404 | 207 | 133ms | excluded-code
375 | /order/300435/archive | 404 | 207 | 208ms | excluded-code
376 | /order/300436/archive | 404 | 207 | 154ms | excluded-code
377 | /order/300437/archive | 404 | 207 | 120ms | excluded-code
378 | /order/300438/archive | 404 | 207 | 128ms | excluded-code
379 | /order/300439/archive | 404 | 207 | 93ms | excluded-code
380 | /order/300440/archive | 404 | 207 | 136ms | excluded-code
381 | /order/300441/archive | 404 | 207 | 140ms | excluded-code
382 | /order/300442/archive | 404 | 207 | 121ms | excluded-code
383 | /order/300443/archive | 404 | 207 | 125ms | excluded-code
384 | /order/300444/archive | 404 | 207 | 162ms | excluded-code
385 | /order/300445/archive | 404 | 207 | 174ms | excluded-code
386 | /order/300446/archive | 404 | 207 | 89ms | excluded-code
387 | /order/300447/archive | 404 | 207 | 174ms | excluded-code
388 | /order/300448/archive | 404 | 207 | 178ms | excluded-code
389 | /order/300449/archive | 404 | 207 | 137ms | excluded-code
390 | /order/300450/archive | 404 | 207 | 166ms | excluded-code
391 | /order/300451/archive | 404 | 207 | 181ms | excluded-code
392 | /order/300452/archive | 404 | 207 | 201ms | excluded-code
393 | /order/300453/archive | 404 | 207 | 143ms | excluded-code
394 | /order/300454/archive | 404 | 207 | 188ms | excluded-code
395 | /order/300455/archive | 404 | 207 | 177ms | excluded-code
396 | /order/300456/archive | 404 | 207 | 151ms | excluded-code
397 | /order/300457/archive | 404 | 207 | 164ms | excluded-code
398 | /order/300458/archive | 404 | 207 | 234ms | excluded-code
399 | /order/300459/archive | 404 | 207 | 209ms | excluded-code
400 | /order/300460/archive | 404 | 207 | 234ms | excluded-code
401 | /order/300461/archive | 404 | 207 | 194ms | excluded-code
402 | /order/300462/archive | 404 | 207 | 142ms | excluded-code
403 | /order/300463/archive | 404 | 207 | 206ms | excluded-code
404 | /order/300464/archive | 404 | 207 | 216ms | excluded-code
405 | /order/300465/archive | 404 | 207 | 200ms | excluded-code
406 | /order/300466/archive | 404 | 207 | 359ms | excluded-code
407 | /order/300467/archive | 404 | 207 | 236ms | excluded-code
408 | /order/300468/archive | 404 | 207 | 169ms | excluded-code
409 | /order/300469/archive | 404 | 207 | 194ms | excluded-code
410 | /order/300470/archive | 404 | 207 | 311ms | excluded-code
411 | /order/300471/archive | 404 | 207 | 267ms | excluded-code
412 | /order/300472/archive | 404 | 207 | 347ms | excluded-code
413 | /order/300473/archive | 404 | 207 | 188ms | excluded-code
414 | /order/300474/archive | 404 | 207 | 165ms | excluded-code
415 | /order/300475/archive | 404 | 207 | 250ms | excluded-code
416 | /order/300476/archive | 404 | 207 | 166ms | excluded-code
417 | /order/300477/archive | 404 | 207 | 213ms | excluded-code
418 | /order/300478/archive | 404 | 207 | 250ms | excluded-code
419 | /order/300479/archive | 404 | 207 | 119ms | excluded-code
420 | /order/300480/archive | 404 | 207 | 218ms | excluded-code
421 | /order/300481/archive | 200 | 4835 | 292ms | 
422 | /order/300482/archive | 404 | 207 | 127ms | excluded-code
423 | /order/300483/archive | 404 | 207 | 237ms | excluded-code
424 | /order/300484/archive | 404 | 207 | 165ms | excluded-code
425 | /order/300485/archive | 404 | 207 | 199ms | excluded-code
426 | /order/300486/archive | 404 | 207 | 173ms | excluded-code
427 | /order/300487/archive | 404 | 207 | 173ms | excluded-code
428 | /order/300488/archive | 404 | 207 | 193ms | excluded-code
429 | /order/300489/archive | 404 | 207 | 167ms | excluded-code
430 | /order/300490/archive | 404 | 207 | 173ms | excluded-code
431 | /order/300491/archive | 404 | 207 | 175ms | excluded-code
432 | /order/300492/archive | 404 | 207 | 161ms | excluded-code
433 | /order/300493/archive | 404 | 207 | 141ms | excluded-code
434 | /order/300494/archive | 404 | 207 | 146ms | excluded-code
435 | /order/300495/archive | 404 | 207 | 135ms | excluded-code
436 | /order/300496/archive | 404 | 207 | 129ms | excluded-code
437 | /order/300497/archive | 404 | 207 | 114ms | excluded-code
438 | /order/300498/archive | 404 | 207 | 115ms | excluded-code
439 | /order/300499/archive | 404 | 207 | 102ms | excluded-code
440 | /order/300500/archive | 404 | 207 | 100ms | excluded-code

[info] multi-packet summary: requests=440, sent=440, responses=440, filtered=435, errors=0, status=map[200:5 404:435]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/19_do_http_request_enum_archive_300061_300500/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/19_do_http_request_enum_archive_300061_300500/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/19_do_http_request_enum_archive_300061_300500/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/19_do_http_request_enum_archive_300061_300500/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/19_do_http_request_enum_archive_300061_300500/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/19_do_http_request_enum_archive_300061_300500/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/19_do_http_request_enum_archive_300061_300500/manifest.json)
