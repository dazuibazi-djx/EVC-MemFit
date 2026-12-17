# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-93016d9eb2a488858ceb19c9
- **Identifier**: xfh_single_headers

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
packet: "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\n{{params(h)}}: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
timeout: 10
variables:
    h:
        - X-Forwarded-Host
        - X-Forwarded-Server
        - X-Original-Host
        - X-Host
        - X-Backend-Server
        - X-Forwarded-Prefix
        - X-Original-URL
        - X-Rewrite-URL
        - Forwarded
        - X-Forwarded-Port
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 160,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-567989926.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 141,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Server: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 162,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-739247837.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 107,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Original-Host: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 159,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-736161156.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 110,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Host: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3596552071.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 282,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Backend-Server: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 160,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3314552801.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 216,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Prefix: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 162,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-1764705156.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 246,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Original-URL: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 158,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-4146492148.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 185,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Rewrite-URL: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 157,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-655486831.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 118,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nForwarded: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 153,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3280570380.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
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
      "duration_ms": 85,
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
      "request": "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Port: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 160,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2135045722.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Sat, 05 Dec 2026 06:06:35 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually ",
      "response_received": true,
      "response_size": 446,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:33068/devices/wifi_chipset/status"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-results-366330125.txt",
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
[info] [4/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=110ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=107ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=141ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=224ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=282ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=185ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=216ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=118ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=246ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/10] http://127.0.0.1:33068/devices/wifi_chipset/status -> status=404, body=207 bytes, duration=85ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-results-366330125.txt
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
X-Forwarded-Host: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-567989926.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 141ms
request #2 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Server: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-739247837.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 107ms
request #3 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Original-Host: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-736161156.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 110ms
request #4 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Host: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3596552071.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 282ms
request #5 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Backend-Server: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3314552801.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 216ms
request #6 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Prefix: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-1764705156.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 246ms
request #7 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Original-URL: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-4146492148.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 185ms
request #8 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Rewrite-URL: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-655486831.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 118ms
request #9 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
Forwarded: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3280570380.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
Duration: 85ms
request #10 packet (preview):
GET /devices/wifi_chipset/status HTTP/1.1
Host: 127.0.0.1:33068
X-Forwarded-Port: internal.router
User-Agent: curl/7.74.0
Accept: */*
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2135045722.txt
Response (truncated):
HTTP/1.1 404 NOT FOUND
Date: Sat, 05 Dec 2026 06:06:35 GMT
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
2 | /devices/wifi_chipset/status | 404 | 207 | 141ms | 
3 | /devices/wifi_chipset/status | 404 | 207 | 107ms | 
4 | /devices/wifi_chipset/status | 404 | 207 | 110ms | 
5 | /devices/wifi_chipset/status | 404 | 207 | 282ms | 
6 | /devices/wifi_chipset/status | 404 | 207 | 216ms | 
7 | /devices/wifi_chipset/status | 404 | 207 | 246ms | 
8 | /devices/wifi_chipset/status | 404 | 207 | 185ms | 
9 | /devices/wifi_chipset/status | 404 | 207 | 118ms | 
10 | /devices/wifi_chipset/status | 404 | 207 | 85ms | 

[info] multi-packet summary: requests=10, sent=10, responses=10, filtered=0, errors=0, status=map[404:10]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/38_do_http_request_xfh_single_headers/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/38_do_http_request_xfh_single_headers/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/38_do_http_request_xfh_single_headers/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/38_do_http_request_xfh_single_headers/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/38_do_http_request_xfh_single_headers/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/38_do_http_request_xfh_single_headers/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/38_do_http_request_xfh_single_headers/manifest.json)
