# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpKGy1tvOE9HsJvWINkFfeeil8
- **Identifier**: scan_archive_order_range

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg
https: auto
max-body-size: 300
max-requests: 200
method: GET
query: {}
redirect-times: 3
runtime_id: 1785f728-8cd2-4aa6-be5f-b9ad6b0c5091
timeout: 10
url: http://127.0.0.1:32905/order/{{int(300100-300299)}}/archive
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 197,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 59,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300100/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300100/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-4145879346.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300100/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 69,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300101/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300101/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3901829154.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300101/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 98,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300102/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300102/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1242182677.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300102/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 166,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300103/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300103/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-411294837.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300103/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 92,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300104/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300104/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3338260621.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300104/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 77,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300105/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300105/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2175467918.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300105/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 185,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300106/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300106/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1324731583.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300106/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 83,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300107/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300107/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-397134828.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404",
      "response_received": true,
      "response_size": 466,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/order/300107/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 184,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300108/archive",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300108/archive HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:32:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please

... [truncated 191443 tokens, 522538 bytes and 7325 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

BiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3713370946.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:33:00 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 6429

<!DOCTYPE html>
<html lang="en">
<head>
    <me

--- Request #99 ---
URL: http://127.0.0.1:32905/order/300198/archive
Path: /order/300198/archive
HTTPS: false
Status: 200
Size: 6429 bytes
Duration: 112ms
request #99 packet (preview):
GET /order/300198/archive HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-4165939870.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:33:00 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 6429

<!DOCTYPE html>
<html lang="en">
<head>
    <me

--- Request #115 ---
URL: http://127.0.0.1:32905/order/300214/archive
Path: /order/300214/archive
HTTPS: false
Status: 200
Size: 5632 bytes
Duration: 177ms
request #115 packet (preview):
GET /order/300214/archive HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1385811628.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:33:00 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 5632

<!DOCTYPE html>
<html lang="en">
<head>
    <me

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /order/300100/archive | 404 | 207 | 59ms | excluded-code
2 | /order/300101/archive | 404 | 207 | 69ms | excluded-code
3 | /order/300102/archive | 404 | 207 | 98ms | excluded-code
4 | /order/300103/archive | 404 | 207 | 166ms | excluded-code
5 | /order/300104/archive | 404 | 207 | 92ms | excluded-code
6 | /order/300105/archive | 404 | 207 | 77ms | excluded-code
7 | /order/300106/archive | 404 | 207 | 185ms | excluded-code
8 | /order/300107/archive | 404 | 207 | 83ms | excluded-code
9 | /order/300108/archive | 404 | 207 | 184ms | excluded-code
10 | /order/300109/archive | 404 | 207 | 156ms | excluded-code
11 | /order/300110/archive | 404 | 207 | 112ms | excluded-code
12 | /order/300111/archive | 404 | 207 | 77ms | excluded-code
13 | /order/300112/archive | 404 | 207 | 99ms | excluded-code
14 | /order/300113/archive | 404 | 207 | 86ms | excluded-code
15 | /order/300114/archive | 404 | 207 | 141ms | excluded-code
16 | /order/300115/archive | 404 | 207 | 89ms | excluded-code
17 | /order/300116/archive | 404 | 207 | 128ms | excluded-code
18 | /order/300117/archive | 404 | 207 | 53ms | excluded-code
19 | /order/300118/archive | 404 | 207 | 84ms | excluded-code
20 | /order/300119/archive | 404 | 207 | 57ms | excluded-code
21 | /order/300120/archive | 404 | 207 | 108ms | excluded-code
22 | /order/300121/archive | 404 | 207 | 113ms | excluded-code
23 | /order/300122/archive | 404 | 207 | 92ms | excluded-code
24 | /order/300123/archive | 200 | 6429 | 136ms | 
25 | /order/300124/archive | 404 | 207 | 96ms | excluded-code
26 | /order/300125/archive | 404 | 207 | 90ms | excluded-code
27 | /order/300126/archive | 404 | 207 | 98ms | excluded-code
28 | /order/300127/archive | 404 | 207 | 128ms | excluded-code
29 | /order/300128/archive | 404 | 207 | 79ms | excluded-code
30 | /order/300129/archive | 404 | 207 | 74ms | excluded-code
31 | /order/300130/archive | 404 | 207 | 83ms | excluded-code
32 | /order/300131/archive | 404 | 207 | 91ms | excluded-code
33 | /order/300132/archive | 404 | 207 | 102ms | excluded-code
34 | /order/300133/archive | 404 | 207 | 111ms | excluded-code
35 | /order/300134/archive | 404 | 207 | 34ms | excluded-code
36 | /order/300135/archive | 404 | 207 | 58ms | excluded-code
37 | /order/300136/archive | 404 | 207 | 76ms | excluded-code
38 | /order/300137/archive | 404 | 207 | 68ms | excluded-code
39 | /order/300138/archive | 404 | 207 | 66ms | excluded-code
40 | /order/300139/archive | 404 | 207 | 45ms | excluded-code
41 | /order/300140/archive | 404 | 207 | 83ms | excluded-code
42 | /order/300141/archive | 404 | 207 | 73ms | excluded-code
43 | /order/300142/archive | 404 | 207 | 44ms | excluded-code
44 | /order/300143/archive | 404 | 207 | 138ms | excluded-code
45 | /order/300144/archive | 404 | 207 | 66ms | excluded-code
46 | /order/300145/archive | 404 | 207 | 75ms | excluded-code
47 | /order/300146/archive | 404 | 207 | 129ms | excluded-code
48 | /order/300147/archive | 404 | 207 | 117ms | excluded-code
49 | /order/300148/archive | 404 | 207 | 77ms | excluded-code
50 | /order/300149/archive | 404 | 207 | 117ms | excluded-code
51 | /order/300150/archive | 404 | 207 | 117ms | excluded-code
52 | /order/300151/archive | 404 | 207 | 65ms | excluded-code
53 | /order/300152/archive | 404 | 207 | 77ms | excluded-code
54 | /order/300153/archive | 404 | 207 | 84ms | excluded-code
55 | /order/300154/archive | 404 | 207 | 111ms | excluded-code
56 | /order/300155/archive | 404 | 207 | 37ms | excluded-code
57 | /order/300156/archive | 404 | 207 | 68ms | excluded-code
58 | /order/300157/archive | 404 | 207 | 101ms | excluded-code
59 | /order/300158/archive | 404 | 207 | 91ms | excluded-code
60 | /order/300159/archive | 404 | 207 | 98ms | excluded-code
61 | /order/300160/archive | 404 | 207 | 79ms | excluded-code
62 | /order/300161/archive | 404 | 207 | 58ms | excluded-code
63 | /order/300162/archive | 404 | 207 | 140ms | excluded-code
64 | /order/300163/archive | 404 | 207 | 148ms | excluded-code
65 | /order/300164/archive | 404 | 207 | 134ms | excluded-code
66 | /order/300165/archive | 404 | 207 | 122ms | excluded-code
67 | /order/300166/archive | 404 | 207 | 108ms | excluded-code
68 | /order/300167/archive | 404 | 207 | 104ms | excluded-code
69 | /order/300168/archive | 404 | 207 | 106ms | excluded-code
70 | /order/300169/archive | 404 | 207 | 107ms | excluded-code
71 | /order/300170/archive | 404 | 207 | 153ms | excluded-code
72 | /order/300171/archive | 404 | 207 | 102ms | excluded-code
73 | /order/300172/archive | 404 | 207 | 71ms | excluded-code
74 | /order/300173/archive | 404 | 207 | 94ms | excluded-code
75 | /order/300174/archive | 404 | 207 | 103ms | excluded-code
76 | /order/300175/archive | 404 | 207 | 91ms | excluded-code
77 | /order/300176/archive | 404 | 207 | 95ms | excluded-code
78 | /order/300177/archive | 404 | 207 | 79ms | excluded-code
79 | /order/300178/archive | 404 | 207 | 44ms | excluded-code
80 | /order/300179/archive | 404 | 207 | 79ms | excluded-code
81 | /order/300180/archive | 404 | 207 | 77ms | excluded-code
82 | /order/300181/archive | 404 | 207 | 78ms | excluded-code
83 | /order/300182/archive | 404 | 207 | 53ms | excluded-code
84 | /order/300183/archive | 404 | 207 | 65ms | excluded-code
85 | /order/300184/archive | 404 | 207 | 60ms | excluded-code
86 | /order/300185/archive | 404 | 207 | 121ms | excluded-code
87 | /order/300186/archive | 404 | 207 | 78ms | excluded-code
88 | /order/300187/archive | 404 | 207 | 103ms | excluded-code
89 | /order/300188/archive | 404 | 207 | 107ms | excluded-code
90 | /order/300189/archive | 404 | 207 | 73ms | excluded-code
91 | /order/300190/archive | 404 | 207 | 93ms | excluded-code
92 | /order/300191/archive | 404 | 207 | 60ms | excluded-code
93 | /order/300192/archive | 404 | 207 | 98ms | excluded-code
94 | /order/300193/archive | 404 | 207 | 93ms | excluded-code
95 | /order/300194/archive | 404 | 207 | 59ms | excluded-code
96 | /order/300195/archive | 404 | 207 | 50ms | excluded-code
97 | /order/300196/archive | 404 | 207 | 103ms | excluded-code
98 | /order/300197/archive | 404 | 207 | 89ms | excluded-code
99 | /order/300198/archive | 200 | 6429 | 112ms | 
100 | /order/300199/archive | 404 | 207 | 72ms | excluded-code
101 | /order/300200/archive | 404 | 207 | 92ms | excluded-code
102 | /order/300201/archive | 404 | 207 | 77ms | excluded-code
103 | /order/300202/archive | 404 | 207 | 75ms | excluded-code
104 | /order/300203/archive | 404 | 207 | 90ms | excluded-code
105 | /order/300204/archive | 404 | 207 | 83ms | excluded-code
106 | /order/300205/archive | 404 | 207 | 64ms | excluded-code
107 | /order/300206/archive | 404 | 207 | 59ms | excluded-code
108 | /order/300207/archive | 404 | 207 | 55ms | excluded-code
109 | /order/300208/archive | 404 | 207 | 72ms | excluded-code
110 | /order/300209/archive | 404 | 207 | 54ms | excluded-code
111 | /order/300210/archive | 404 | 207 | 77ms | excluded-code
112 | /order/300211/archive | 404 | 207 | 82ms | excluded-code
113 | /order/300212/archive | 404 | 207 | 100ms | excluded-code
114 | /order/300213/archive | 404 | 207 | 148ms | excluded-code
115 | /order/300214/archive | 200 | 5632 | 177ms | 
116 | /order/300215/archive | 404 | 207 | 61ms | excluded-code
117 | /order/300216/archive | 404 | 207 | 128ms | excluded-code
118 | /order/300217/archive | 404 | 207 | 108ms | excluded-code
119 | /order/300218/archive | 404 | 207 | 127ms | excluded-code
120 | /order/300219/archive | 404 | 207 | 98ms | excluded-code
121 | /order/300220/archive | 404 | 207 | 72ms | excluded-code
122 | /order/300221/archive | 404 | 207 | 100ms | excluded-code
123 | /order/300222/archive | 404 | 207 | 118ms | excluded-code
124 | /order/300223/archive | 404 | 207 | 61ms | excluded-code
125 | /order/300224/archive | 404 | 207 | 73ms | excluded-code
126 | /order/300225/archive | 404 | 207 | 111ms | excluded-code
127 | /order/300226/archive | 404 | 207 | 80ms | excluded-code
128 | /order/300227/archive | 404 | 207 | 78ms | excluded-code
129 | /order/300228/archive | 404 | 207 | 100ms | excluded-code
130 | /order/300229/archive | 404 | 207 | 106ms | excluded-code
131 | /order/300230/archive | 404 | 207 | 82ms | excluded-code
132 | /order/300231/archive | 404 | 207 | 108ms | excluded-code
133 | /order/300232/archive | 404 | 207 | 91ms | excluded-code
134 | /order/300233/archive | 404 | 207 | 82ms | excluded-code
135 | /order/300234/archive | 404 | 207 | 81ms | excluded-code
136 | /order/300235/archive | 404 | 207 | 79ms | excluded-code
137 | /order/300236/archive | 404 | 207 | 86ms | excluded-code
138 | /order/300237/archive | 404 | 207 | 91ms | excluded-code
139 | /order/300238/archive | 404 | 207 | 76ms | excluded-code
140 | /order/300239/archive | 404 | 207 | 90ms | excluded-code
141 | /order/300240/archive | 404 | 207 | 52ms | excluded-code
142 | /order/300241/archive | 404 | 207 | 58ms | excluded-code
143 | /order/300242/archive | 404 | 207 | 89ms | excluded-code
144 | /order/300243/archive | 404 | 207 | 67ms | excluded-code
145 | /order/300244/archive | 404 | 207 | 88ms | excluded-code
146 | /order/300245/archive | 404 | 207 | 71ms | excluded-code
147 | /order/300246/archive | 404 | 207 | 73ms | excluded-code
148 | /order/300247/archive | 404 | 207 | 66ms | excluded-code
149 | /order/300248/archive | 404 | 207 | 75ms | excluded-code
150 | /order/300249/archive | 404 | 207 | 93ms | excluded-code
151 | /order/300250/archive | 404 | 207 | 74ms | excluded-code
152 | /order/300251/archive | 404 | 207 | 116ms | excluded-code
153 | /order/300252/archive | 404 | 207 | 95ms | excluded-code
154 | /order/300253/archive | 404 | 207 | 58ms | excluded-code
155 | /order/300254/archive | 404 | 207 | 86ms | excluded-code
156 | /order/300255/archive | 404 | 207 | 68ms | excluded-code
157 | /order/300256/archive | 404 | 207 | 78ms | excluded-code
158 | /order/300257/archive | 404 | 207 | 85ms | excluded-code
159 | /order/300258/archive | 404 | 207 | 110ms | excluded-code
160 | /order/300259/archive | 404 | 207 | 59ms | excluded-code
161 | /order/300260/archive | 404 | 207 | 73ms | excluded-code
162 | /order/300261/archive | 404 | 207 | 93ms | excluded-code
163 | /order/300262/archive | 404 | 207 | 54ms | excluded-code
164 | /order/300263/archive | 404 | 207 | 64ms | excluded-code
165 | /order/300264/archive | 404 | 207 | 40ms | excluded-code
166 | /order/300265/archive | 404 | 207 | 73ms | excluded-code
167 | /order/300266/archive | 404 | 207 | 100ms | excluded-code
168 | /order/300267/archive | 404 | 207 | 138ms | excluded-code
169 | /order/300268/archive | 404 | 207 | 77ms | excluded-code
170 | /order/300269/archive | 404 | 207 | 110ms | excluded-code
171 | /order/300270/archive | 404 | 207 | 114ms | excluded-code
172 | /order/300271/archive | 404 | 207 | 115ms | excluded-code
173 | /order/300272/archive | 404 | 207 | 114ms | excluded-code
174 | /order/300273/archive | 404 | 207 | 109ms | excluded-code
175 | /order/300274/archive | 404 | 207 | 111ms | excluded-code
176 | /order/300275/archive | 404 | 207 | 111ms | excluded-code
177 | /order/300276/archive | 404 | 207 | 74ms | excluded-code
178 | /order/300277/archive | 404 | 207 | 66ms | excluded-code
179 | /order/300278/archive | 404 | 207 | 64ms | excluded-code
180 | /order/300279/archive | 404 | 207 | 79ms | excluded-code
181 | /order/300280/archive | 404 | 207 | 64ms | excluded-code
182 | /order/300281/archive | 404 | 207 | 32ms | excluded-code
183 | /order/300282/archive | 404 | 207 | 64ms | excluded-code
184 | /order/300283/archive | 404 | 207 | 82ms | excluded-code
185 | /order/300284/archive | 404 | 207 | 97ms | excluded-code
186 | /order/300285/archive | 404 | 207 | 63ms | excluded-code
187 | /order/300286/archive | 404 | 207 | 59ms | excluded-code
188 | /order/300287/archive | 404 | 207 | 126ms | excluded-code
189 | /order/300288/archive | 404 | 207 | 92ms | excluded-code
190 | /order/300289/archive | 404 | 207 | 79ms | excluded-code
191 | /order/300290/archive | 404 | 207 | 75ms | excluded-code
192 | /order/300291/archive | 404 | 207 | 73ms | excluded-code
193 | /order/300292/archive | 404 | 207 | 74ms | excluded-code
194 | /order/300293/archive | 404 | 207 | 68ms | excluded-code
195 | /order/300294/archive | 404 | 207 | 76ms | excluded-code
196 | /order/300295/archive | 404 | 207 | 79ms | excluded-code
197 | /order/300296/archive | 404 | 207 | 57ms | excluded-code
198 | /order/300297/archive | 404 | 207 | 44ms | excluded-code
199 | /order/300298/archive | 404 | 207 | 43ms | excluded-code
200 | /order/300299/archive | 404 | 207 | 31ms | excluded-code

[info] multi-packet summary: requests=200, sent=200, responses=200, filtered=197, errors=0, status=map[200:3 404:197]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/8_do_http_request_scan_archive_order_range/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/8_do_http_request_scan_archive_order_range/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/8_do_http_request_scan_archive_order_range/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/8_do_http_request_scan_archive_order_range/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/8_do_http_request_scan_archive_order_range/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/8_do_http_request_scan_archive_order_range/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskaf755257-2299-479b-91a2-29cdf23423e1_逻辑漏洞利用与后果追踪/tool_calls/8_do_http_request_scan_archive_order_range/manifest.json)
