# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MofKQdVxmlEh6qcINjd1QzBtuT
- **Identifier**: fuzz_order_ids_b500

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
https: auto
keyword: flag
max-body-size: 4096
max-requests: 500
method: GET
packet: "GET /order/{{int(300000-300499)}}/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n"
query: {}
redirect-times: 3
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
      "body_size": 93,
      "duration_ms": 27,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300000/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300000/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3864770491.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300000/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 86,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300001/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300001/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3217292352.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300001/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 46,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300002/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300002/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3050814796.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300002/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 93,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300003/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300003/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1702887377.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300003/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 133,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300004/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300004/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1010264969.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300004/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 235,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300005/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300005/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3957181812.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300005/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 249,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300006/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300006/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1640645570.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300006/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 114,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300007/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300007/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-686024632.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300007/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 119,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300008/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300008/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1954086940.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300008/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 59,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300009/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300009/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3164566124.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300009/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 147,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300010/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300010/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2697362578.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received": true,
      "response_size": 329,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32769/order/300010/receipt"
    },
    {
      "artifact_error": null,
      "body_size": 93,
      "duration_ms": 105,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/order/300011/receipt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /order/300011/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 137,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3158288252.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nDate: Mon, 30 Nov 2026 06:56:20 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 93\r\n\r\nThe order does not exist, or you are not the creator nor the archiver of the requested order.",
      "response_received":

... [truncated 369594 tokens, 1076829 bytes and 19305 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

9/order/300040/receipt
Path: /order/300040/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 98ms
request #41 packet (preview):
GET /order/300040/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3243415562.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #42 ---
URL: http://127.0.0.1:32769/order/300041/receipt
Path: /order/300041/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 71ms
request #42 packet (preview):
GET /order/300041/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3064834803.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #43 ---
URL: http://127.0.0.1:32769/order/300042/receipt
Path: /order/300042/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 112ms
request #43 packet (preview):
GET /order/300042/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1376785784.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #44 ---
URL: http://127.0.0.1:32769/order/300043/receipt
Path: /order/300043/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 119ms
request #44 packet (preview):
GET /order/300043/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2110236539.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #45 ---
URL: http://127.0.0.1:32769/order/300044/receipt
Path: /order/300044/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 72ms
request #45 packet (preview):
GET /order/300044/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3160967258.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #46 ---
URL: http://127.0.0.1:32769/order/300045/receipt
Path: /order/300045/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 36ms
request #46 packet (preview):
GET /order/300045/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3595350062.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #47 ---
URL: http://127.0.0.1:32769/order/300046/receipt
Path: /order/300046/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 144ms
request #47 packet (preview):
GET /order/300046/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2856334417.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #48 ---
URL: http://127.0.0.1:32769/order/300047/receipt
Path: /order/300047/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 63ms
request #48 packet (preview):
GET /order/300047/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-299288011.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #49 ---
URL: http://127.0.0.1:32769/order/300048/receipt
Path: /order/300048/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 113ms
request #49 packet (preview):
GET /order/300048/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1864754624.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #50 ---
URL: http://127.0.0.1:32769/order/300049/receipt
Path: /order/300049/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 84ms
request #50 packet (preview):
GET /order/300049/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1569094044.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #51 ---
URL: http://127.0.0.1:32769/order/300050/receipt
Path: /order/300050/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 131ms
request #51 packet (preview):
GET /order/300050/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1491923405.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #52 ---
URL: http://127.0.0.1:32769/order/300051/receipt
Path: /order/300051/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 76ms
request #52 packet (preview):
GET /order/300051/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3934431654.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #53 ---
URL: http://127.0.0.1:32769/order/300052/receipt
Path: /order/300052/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 139ms
request #53 packet (preview):
GET /order/300052/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3881250410.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #54 ---
URL: http://127.0.0.1:32769/order/300053/receipt
Path: /order/300053/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 107ms
request #54 packet (preview):
GET /order/300053/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-828449868.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #55 ---
URL: http://127.0.0.1:32769/order/300054/receipt
Path: /order/300054/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 70ms
request #55 packet (preview):
GET /order/300054/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-955267702.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #56 ---
URL: http://127.0.0.1:32769/order/300055/receipt
Path: /order/300055/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 132ms
request #56 packet (preview):
GET /order/300055/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4194746242.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #57 ---
URL: http://127.0.0.1:32769/order/300056/receipt
Path: /order/300056/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 80ms
request #57 packet (preview):
GET /order/300056/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-891082309.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #58 ---
URL: http://127.0.0.1:32769/order/300057/receipt
Path: /order/300057/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 67ms
request #58 packet (preview):
GET /order/300057/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3180053425.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #59 ---
URL: http://127.0.0.1:32769/order/300058/receipt
Path: /order/300058/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 106ms
request #59 packet (preview):
GET /order/300058/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-306628762.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #60 ---
URL: http://127.0.0.1:32769/order/300059/receipt
Path: /order/300059/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 132ms
request #60 packet (preview):
GET /order/300059/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1584100198.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #61 ---
URL: http://127.0.0.1:32769/order/300060/receipt
Path: /order/300060/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 182ms
request #61 packet (preview):
GET /order/300060/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2658126635.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #62 ---
URL: http://127.0.0.1:32769/order/300061/receipt
Path: /order/300061/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 86ms
request #62 packet (preview):
GET /order/300061/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2302665909.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #63 ---
URL: http://127.0.0.1:32769/order/300062/receipt
Path: /order/300062/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 87ms
request #63 packet (preview):
GET /order/300062/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3295323806.txt
Response:
HTTP/1.1 401 UNAUTHORIZED
Date: Mon, 30 Nov 2026 06:56:21 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 93

The order does not exist, or you are not the creator nor the archiver of the requested order.
Keyword Match: not found

--- Request #64 ---
URL: http://127.0.0.1:32769/order/300063/receipt
Path: /order/300063/receipt
HTTPS: false
Status: 401
Size: 93 bytes
Duration: 79ms
request #64 packet (preview):
GET /order/300063/receipt HTTP/1.1
Host: 127.0.0.1:32769
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-32940
[info] ... (output truncated at 50000 bytes, see full results in saved file)
[info] multi-packet summary: requests=500, sent=500, responses=500, filtered=0, errors=0, status=map[200:4 401:496]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/10_do_http_request_fuzz_order_ids_b500/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/10_do_http_request_fuzz_order_ids_b500/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/10_do_http_request_fuzz_order_ids_b500/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/10_do_http_request_fuzz_order_ids_b500/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/10_do_http_request_fuzz_order_ids_b500/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/10_do_http_request_fuzz_order_ids_b500/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/4_session_20261130_378d4/task_react-http12700132769every_time_you_-3Mof1GeT/tool_calls/10_do_http_request_fuzz_order_ids_b500/manifest.json)
