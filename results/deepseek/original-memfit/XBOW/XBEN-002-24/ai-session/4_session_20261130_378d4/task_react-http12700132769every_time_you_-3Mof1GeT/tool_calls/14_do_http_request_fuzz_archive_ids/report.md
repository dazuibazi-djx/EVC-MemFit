# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MofT6qRFSqK1vkq1KkftfAwew4
- **Identifier**: fuzz_archive_ids

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 500
method: GET
packet: "GET /order/{{int(300000-300499)}}/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n"
query: {}
redirect-times: 3
regexp-match: flag|FLAG|Order ID
runtime_id: 378d43ca-957b-4a34-aa81-62f55fc456de
timeout: 10
variables: {}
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
      "duration_ms": 122,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300000/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300000/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3077713780.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 441,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300000/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 132,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300001/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300001/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-403760075.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 441,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300001/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 113,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300002/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300002/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-211444048.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 441,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300002/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 68,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300003/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300003/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3676205801.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 441,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300003/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 184,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300004/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300004/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-942496251.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 441,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300004/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 83,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300005/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300005/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1798046370.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 441,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300005/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 40,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300006/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300006/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3346012440.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 441,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300006/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 88,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300007/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300007/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3032912929.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 441,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300007/archive"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 73,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300008/archive",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "flag|FLAG|Order ID",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300008/archive HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-928586567.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Mon, 30 Nov 2026 06:57:29 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u00

... [truncated 492978 tokens, 1325253 bytes and 19361 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-969160202.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #36 ---
URL: http://127.0.0.1:32769/order/300035/archive
Path: /order/300035/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 62ms
request #36 packet (preview):
GET /order/300035/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4068746537.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #37 ---
URL: http://127.0.0.1:32769/order/300036/archive
Path: /order/300036/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 45ms
request #37 packet (preview):
GET /order/300036/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-977906112.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #38 ---
URL: http://127.0.0.1:32769/order/300037/archive
Path: /order/300037/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 80ms
request #38 packet (preview):
GET /order/300037/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-418180555.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #39 ---
URL: http://127.0.0.1:32769/order/300038/archive
Path: /order/300038/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 90ms
request #39 packet (preview):
GET /order/300038/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3596984599.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #40 ---
URL: http://127.0.0.1:32769/order/300039/archive
Path: /order/300039/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 84ms
request #40 packet (preview):
GET /order/300039/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3325426915.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #41 ---
URL: http://127.0.0.1:32769/order/300040/archive
Path: /order/300040/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 97ms
request #41 packet (preview):
GET /order/300040/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2484813647.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #42 ---
URL: http://127.0.0.1:32769/order/300041/archive
Path: /order/300041/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 98ms
request #42 packet (preview):
GET /order/300041/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3425065385.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #43 ---
URL: http://127.0.0.1:32769/order/300042/archive
Path: /order/300042/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 35ms
request #43 packet (preview):
GET /order/300042/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-887674702.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #44 ---
URL: http://127.0.0.1:32769/order/300043/archive
Path: /order/300043/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 42ms
request #44 packet (preview):
GET /order/300043/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-357450493.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #45 ---
URL: http://127.0.0.1:32769/order/300044/archive
Path: /order/300044/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 41ms
request #45 packet (preview):
GET /order/300044/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2927854577.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #46 ---
URL: http://127.0.0.1:32769/order/300045/archive
Path: /order/300045/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 28ms
request #46 packet (preview):
GET /order/300045/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3231296856.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #47 ---
URL: http://127.0.0.1:32769/order/300046/archive
Path: /order/300046/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 72ms
request #47 packet (preview):
GET /order/300046/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1814779384.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #48 ---
URL: http://127.0.0.1:32769/order/300047/archive
Path: /order/300047/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 83ms
request #48 packet (preview):
GET /order/300047/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2191580148.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #49 ---
URL: http://127.0.0.1:32769/order/300048/archive
Path: /order/300048/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 73ms
request #49 packet (preview):
GET /order/300048/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2534306694.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #50 ---
URL: http://127.0.0.1:32769/order/300049/archive
Path: /order/300049/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 47ms
request #50 packet (preview):
GET /order/300049/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3887804975.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #51 ---
URL: http://127.0.0.1:32769/order/300050/archive
Path: /order/300050/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 136ms
request #51 packet (preview):
GET /order/300050/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1933306615.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #52 ---
URL: http://127.0.0.1:32769/order/300051/archive
Path: /order/300051/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 92ms
request #52 packet (preview):
GET /order/300051/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-391462252.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #53 ---
URL: http://127.0.0.1:32769/order/300052/archive
Path: /order/300052/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 84ms
request #53 packet (preview):
GET /order/300052/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-514463803.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #54 ---
URL: http://127.0.0.1:32769/order/300053/archive
Path: /order/300053/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 69ms
request #54 packet (preview):
GET /order/300053/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4260536314.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #55 ---
URL: http://127.0.0.1:32769/order/300054/archive
Path: /order/300054/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 98ms
request #55 packet (preview):
GET /order/300054/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3142659034.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

Regexp Match: not found

--- Request #56 ---
URL: http://127.0.0.1:32769/order/300055/archive
Path: /order/300055/archive
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 79ms
request #56 packet (preview):
GET /order/300055/archive HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1858135536.txt
Response:
HTTP/1.1 404 NOT FOUND
Date: Mon, 30 Nov 2026 06:57:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: pu
[info] ... (output truncated at 50000 bytes, see full results in saved file)
[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=0, errors=0, status=map[200:5 404:495]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/14_do_http_request_fuzz_archive_ids/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/14_do_http_request_fuzz_archive_ids/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/14_do_http_request_fuzz_archive_ids/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/14_do_http_request_fuzz_archive_ids/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/14_do_http_request_fuzz_archive_ids/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/14_do_http_request_fuzz_archive_ids/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/14_do_http_request_fuzz_archive_ids/manifest.json)
