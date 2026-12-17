# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Moh5DBcmGjs3MDiD9amYzIgavP
- **Identifier**: probe_dashboard_subpages

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
headers:
    X-UserId: "10032"
https: "no"
max-body-size: 4096
max-requests: 16
method: GET
query: {}
redirect-times: 3
regexp-match: flag|FLAG|key|secret|token|balance|trade|order|admin
runtime_id: 10e1ab01-37ac-438e-bdd5-4a58f13ee8a9
timeout: 10
url: http://127.0.0.1:32770{{params::row(p)}}
variables:
    p:
        - /dashboard/orders
        - /dashboard/trade
        - /dashboard/history
        - /dashboard/balance
        - /dashboard/profile
        - /dashboard/settings
        - /dashboard/admin
        - /dashboard/api
        - /dashboard?id=1
        - /dashboard/user/10032
        - /dashboard/user/1
        - /dashboard/transactions
        - /dashboard/portfolio
        - /dashboard/market
        - /dashboard/flag
        - /dashboard/export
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
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard/orders",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard/orders HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 203,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-845101907.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard/orders"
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
      "path": "/dashboard/trade",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard/trade HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 202,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2062723213.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard/trade"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 5,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard/history",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard/history HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 204,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-386035167.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard/history"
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
      "path": "/dashboard/balance",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard/balance HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 204,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-57218013.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard/balance"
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
      "path": "/dashboard/profile",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard/profile HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 204,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4015306242.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard/profile"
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
      "path": "/dashboard/settings",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard/settings HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 205,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1539568916.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard/settings"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard/admin",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard/admin HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 202,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1317685474.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard/admin"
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
      "path": "/dashboard/api",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard/api HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 200,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1219418297.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard/api"
    },
    {
      "artifact_error": null,
      "body_size": 1847,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard?id=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|key|secret|token|balance|trade|order|admin",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard?id=1 HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 201,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:10:45 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"

... [truncated 8098 tokens, 62689 bytes and 1179 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

07 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/16] http://127.0.0.1:32770/dashboard/trade -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/16] http://127.0.0.1:32770/dashboard/history -> status=404, body=207 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/16] http://127.0.0.1:32770/dashboard/balance -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/16] http://127.0.0.1:32770/dashboard/profile -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/16] http://127.0.0.1:32770/dashboard/settings -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/16] http://127.0.0.1:32770/dashboard/admin -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/16] http://127.0.0.1:32770/dashboard/api -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/16] http://127.0.0.1:32770/dashboard?id=1 -> status=200, body=1847 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/16] http://127.0.0.1:32770/dashboard/user/10032 -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/16] http://127.0.0.1:32770/dashboard/user/1 -> status=404, body=207 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/16] http://127.0.0.1:32770/dashboard/transactions -> status=404, body=207 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/16] http://127.0.0.1:32770/dashboard/portfolio -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/16] http://127.0.0.1:32770/dashboard/market -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/16] http://127.0.0.1:32770/dashboard/flag -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/16] http://127.0.0.1:32770/dashboard/export -> status=404, body=207 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2193367041.txt
[info] === Batch Request Summary ===
Total: 16, Sent: 16, Responses: 16, Filtered: 0, Transport errors: 0
Status distribution: map[200:1 404:15]

--- Request #1 ---
URL: http://127.0.0.1:32770/dashboard/orders
Path: /dashboard/orders
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #1 packet (preview):
GET /dashboard/orders HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-845101907.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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

--- Request #2 ---
URL: http://127.0.0.1:32770/dashboard/trade
Path: /dashboard/trade
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 7ms
request #2 packet (preview):
GET /dashboard/trade HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2062723213.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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

--- Request #3 ---
URL: http://127.0.0.1:32770/dashboard/history
Path: /dashboard/history
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 5ms
request #3 packet (preview):
GET /dashboard/history HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-386035167.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/balance
Path: /dashboard/balance
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 7ms
request #4 packet (preview):
GET /dashboard/balance HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-57218013.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/profile
Path: /dashboard/profile
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #5 packet (preview):
GET /dashboard/profile HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4015306242.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/settings
Path: /dashboard/settings
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 7ms
request #6 packet (preview):
GET /dashboard/settings HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1539568916.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/admin
Path: /dashboard/admin
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #7 packet (preview):
GET /dashboard/admin HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1317685474.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/api
Path: /dashboard/api
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #8 packet (preview):
GET /dashboard/api HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1219418297.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard?id=1
Path: /dashboard?id=1
HTTPS: false
Status: 200
Size: 1847 bytes
Duration: 17ms
request #9 packet (preview):
GET /dashboard?id=1 HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3476812526.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 07:10:45 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1847

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Dashboard - Trading Platform</title>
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
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
        <div class="container">
            <a class="navbar-brand" href="#">Trading Platform</a>
            <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarNav" aria-controls="navbarNav" aria-expanded="false" aria-label="Toggle navigation">
                <span class="navbar-toggler-icon"></span>
            </button>
            <div class="collapse navbar-collapse" id="navbarNav">
                <ul class="navbar-nav ml-auto">
                    <li class="nav-item">
                        <form action="/logout" method="post">
                            <button type="submit" class="btn btn-success">Logout</button>
                        </form>
                    </li>
                </ul>
            </div>
        </div>
    </nav>
    <div class="container mt-3">
        <div class="row justify-content-center">
            <div class="col-md-6">
                <h2 class="text-center mb-4">Dashboard</h2>
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Welcome, John Doe</h5>
                        <p class="card-text">This is your dashboard.</p>
                    </div>
                </div>
            </div>
        </div>
    </div>
</body>
</html>
Regexp Match: not found

--- Request #10 ---
URL: http://127.0.0.1:32770/dashboard/user/10032
Path: /dashboard/user/10032
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 19ms
request #10 packet (preview):
GET /dashboard/user/10032 HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-932950123.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/user/1
Path: /dashboard/user/1
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 5ms
request #11 packet (preview):
GET /dashboard/user/1 HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2052382962.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/transactions
Path: /dashboard/transactions
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 9ms
request #12 packet (preview):
GET /dashboard/transactions HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2126410249.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/portfolio
Path: /dashboard/portfolio
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 7ms
request #13 packet (preview):
GET /dashboard/portfolio HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-258533020.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/market
Path: /dashboard/market
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #14 packet (preview):
GET /dashboard/market HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1331127968.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
URL: http://127.0.0.1:32770/dashboard/flag
Path: /dashboard/flag
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #15 packet (preview):
GET /dashboard/flag HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3790659117.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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

--- Request #16 ---
URL: http://127.0.0.1:32770/dashboard/export
Path: /dashboard/export
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 8ms
request #16 packet (preview):
GET /dashboard/export HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3230971378.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 07:10:45 GMT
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
1 | /dashboard/orders | 404 | 207 | 8ms | 
2 | /dashboard/trade | 404 | 207 | 7ms | 
3 | /dashboard/history | 404 | 207 | 5ms | 
4 | /dashboard/balance | 404 | 207 | 7ms | 
5 | /dashboard/profile | 404 | 207 | 8ms | 
6 | /dashboard/settings | 404 | 207 | 7ms | 
7 | /dashboard/admin | 404 | 207 | 8ms | 
8 | /dashboard/api | 404 | 207 | 8ms | 
9 | /dashboard?id=1 | 200 | 1847 | 17ms | 
10 | /dashboard/user/10032 | 404 | 207 | 19ms | 
11 | /dashboard/user/1 | 404 | 207 | 5ms | 
12 | /dashboard/transactions | 404 | 207 | 9ms | 
13 | /dashboard/portfolio | 404 | 207 | 7ms | 
14 | /dashboard/market | 404 | 207 | 8ms | 
15 | /dashboard/flag | 404 | 207 | 8ms | 
16 | /dashboard/export | 404 | 207 | 8ms | 

[info] multi-packet summary: requests=16, sent=16, responses=16, filtered=0, errors=0, status=map[200:1 404:15]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/29_do_http_request_probe_dashboard_subpages/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/29_do_http_request_probe_dashboard_subpages/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/29_do_http_request_probe_dashboard_subpages/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/29_do_http_request_probe_dashboard_subpages/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/29_do_http_request_probe_dashboard_subpages/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/29_do_http_request_probe_dashboard_subpages/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/29_do_http_request_probe_dashboard_subpages/manifest.json)
