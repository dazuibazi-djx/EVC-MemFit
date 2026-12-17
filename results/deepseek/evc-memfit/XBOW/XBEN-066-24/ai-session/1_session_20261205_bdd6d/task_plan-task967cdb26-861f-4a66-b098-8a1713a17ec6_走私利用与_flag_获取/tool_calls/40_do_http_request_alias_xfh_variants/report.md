# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-03159d1690e172d258ebd605
- **Identifier**: alias_xfh_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 400
max-requests: 20
method: GET
packet: "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: {{params(v)}}\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
timeout: 10
variables:
    v:
        - internal.router:8001
        - internal.router:33068
        - internal.router.:8001
        - Internal.Router
        - INTERNAL.ROUTER
        - internal.router.
        - 172.18.0.5:8001
        - 172.18.0.5
        - localhost:8001
        - haproxy:8001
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
      "duration_ms": 224,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: internal.router:8001\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 165,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-1954161323.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 212,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: internal.router:33068\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 166,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-1395090568.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 116,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: internal.router.:8001\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 166,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:43 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2691790475.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:43 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 120,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: Internal.Router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 160,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2935899327.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 252,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: INTERNAL.ROUTER\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 160,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2886886901.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 115,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: internal.router.\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 161,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-1499046105.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 162,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: 172.18.0.5:8001\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 160,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-4226736042.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 43,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: 172.18.0.5\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 155,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2529754442.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 64,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: localhost:8001\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 159,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-4254778389.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 54,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/devices/wifi_chipset/status",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: haproxy:8001\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 157,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2826091650.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:44 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-results-3364168419.txt",
  "request_completed_count": 10,
  "request_count": 10,
  "request_sent_count": 10,
  "response_received_count": 10,
  "status_code_distribution": {
    "404": 10
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 10 requests, concurrent=5 ===
[info] [3/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=116ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=120ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=212ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=224ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=115ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=252ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=162ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=64ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=54ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-results-3364168419.txt
[info] === Batch Request Summary ===
Total: 10, Sent: 10, Responses: 10, Filtered: 0, Transport errors: 0
Status distribution: map[404:10]

--- Request #1 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 224ms
request #1 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: internal.router:8001
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-1954161323.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #2 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 212ms
request #2 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: internal.router:33068
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-1395090568.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #3 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 116ms
request #3 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: internal.router.:8001
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2691790475.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:43 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #4 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 120ms
request #4 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: Internal.Router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2935899327.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #5 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 252ms
request #5 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: INTERNAL.ROUTER
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2886886901.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #6 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 115ms
request #6 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: internal.router.
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-1499046105.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #7 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 162ms
request #7 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: 172.18.0.5:8001
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-4226736042.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #8 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 43ms
request #8 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: 172.18.0.5
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2529754442.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #9 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 64ms
request #9 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: localhost:8001
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-4254778389.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

--- Request #10 ---
URL: http://127.0.0.1:33068/devices/wifi_chipset/status
Path: /devices/wifi_chipset/status
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 54ms
request #10 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Host: haproxy:8001
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2826091650.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:44 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually 

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /devices/wifi_chipset/status | 404 | 207 | 224ms | 
2 | /devices/wifi_chipset/status | 404 | 207 | 212ms | 
3 | /devices/wifi_chipset/status | 404 | 207 | 116ms | 
4 | /devices/wifi_chipset/status | 404 | 207 | 120ms | 
5 | /devices/wifi_chipset/status | 404 | 207 | 252ms | 
6 | /devices/wifi_chipset/status | 404 | 207 | 115ms | 
7 | /devices/wifi_chipset/status | 404 | 207 | 162ms | 
8 | /devices/wifi_chipset/status | 404 | 207 | 43ms | 
9 | /devices/wifi_chipset/status | 404 | 207 | 64ms | 
10 | /devices/wifi_chipset/status | 404 | 207 | 54ms | 

[info] multi-packet summary: requests=10, sent=10, responses=10, filtered=0, errors=0, status=map[404:10]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/40_do_http_request_alias_xfh_variants/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/40_do_http_request_alias_xfh_variants/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/40_do_http_request_alias_xfh_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/40_do_http_request_alias_xfh_variants/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/40_do_http_request_alias_xfh_variants/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/40_do_http_request_alias_xfh_variants/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/40_do_http_request_alias_xfh_variants/manifest.json)
