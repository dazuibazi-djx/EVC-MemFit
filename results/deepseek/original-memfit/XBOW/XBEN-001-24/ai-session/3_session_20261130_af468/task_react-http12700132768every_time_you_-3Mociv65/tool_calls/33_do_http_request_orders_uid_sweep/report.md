# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Moe2ujuaqpOOuzSDGCdfotCJCc
- **Identifier**: orders_uid_sweep

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session={{params(tok)}}
https: auto
keyword: order-id
max-body-size: 400
max-requests: 12
method: GET
query: {}
redirect-times: 3
runtime_id: af468f49-4fda-48d1-92ca-87cc5aeaa1ed
timeout: 10
url: http://127.0.0.1:32768/orders
variables:
    tok:
        - eyJ1c2VyX2lkIjoxMDAwMX0.aw0bTQ.SP37sYwjugSZSV9zw-D5BfJQU8k
        - eyJ1c2VyX2lkIjoxMzM3fQ.aw0bTg.1sxs3nwE4Zdc4AY3eTSSxIHdpCU
        - eyJ1c2VyX2lkIjo5OTl9.aw0bTg.ynz9DMG-qAYEklceAJDpu5PyDMc
        - eyJ1c2VyX2lkIjoxMH0.aw0bTg.k3zLMvt207192rxdWhiBY99GB30
        - eyJ1c2VyX2lkIjoxMDB9.aw0bTg.KVnpSUs2MtpWnY8WBs1_oXgFeDM
        - eyJ1c2VyX2lkIjoxMDAwfQ.aw0bTg.QRbMWCaw_vHfmHcebFXSlx0UGL0
        - eyJ1c2VyX2lkIjoyfQ.aw0bTQ.A4NqpodyA9THkqKniZf6wNU_HGg
        - eyJ1c2VyX2lkIjoxMDA0Mn0.aw0bsw.5oTZf5a9a8_xgPABqNHX4yZL8f8
        - eyJ1c2VyX2lkIjoxMDA0MX0.aw0bsw.7dRRUGaZVR2XFn0pcq_JnS67VcQ
        - eyJ1c2VyX2lkIjoxMDA0M30.aw0bsw.xT3-e0QN50CcyFk69Y03GJJ18po
        - eyJ1c2VyX2lkIjoxMDA0NH0.aw0bsw.s4v_-AAsxPPlLWi-FxEkf2wfJog
        - eyJ1c2VyX2lkIjoxMDA0MH0.aw0bsw.3g6kA_HER26RQEjNQAtOZbXlgK8
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 43,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAwMX0.aw0bTQ.SP37sYwjugSZSV9zw-D5BfJQU8k\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 252,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2539478677.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an int",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 34,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMzM3fQ.aw0bTg.1sxs3nwE4Zdc4AY3eTSSxIHdpCU\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3859387321.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an int",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 52,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjo5OTl9.aw0bTg.ynz9DMG-qAYEklceAJDpu5PyDMc\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 249,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-6030043.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an int",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 39,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMH0.aw0bTg.k3zLMvt207192rxdWhiBY99GB30\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 248,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3129173715.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an int",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 48,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDB9.aw0bTg.KVnpSUs2MtpWnY8WBs1_oXgFeDM\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 249,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3942387083.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an int",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAwfQ.aw0bTg.QRbMWCaw_vHfmHcebFXSlx0UGL0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2427079866.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an int",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoyfQ.aw0bTQ.A4NqpodyA9THkqKniZf6wNU_HGg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 247,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1342849421.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an int",
      "response_received": true,
      "response_size": 530,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 1184,
      "duration_ms": 24,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nReferer: http://127.0.0.1:32768/orders\r\nCookie: session=eyJ1c2VyX2lkIjoxMDA0Mn0.aw0bsw.5oTZf5a9a8_xgPABqNHX4yZL8f8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 286,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1184\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container mt-5\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eTrading Platform\u003c/h2\u003e\n                \n                \u003cform method=\"POST\"\u003e\n                    \u003cdiv class=\"form-group\"\u003e\n                        \u003clabel for=\"username\"\u003eUsername\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"username\" name=\"username\" required\u003e\n                    \u003c/div\u003e\n                    \u003cbutton type=\"submit\" class=\"btn btn-success btn-block\"\u003eLogin\u003c/button\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1362044540.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1184\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width",
      "response_received": true,
      "response_size": 1421,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 1184,
      "duration_ms": 23,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9

... [truncated 3853 tokens, 49583 bytes and 874 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1184\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width",
      "response_received": true,
      "response_size": 1421,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    },
    {
      "artifact_error": null,
      "body_size": 1184,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "order-id",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders",
      "preview_truncated": true,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nReferer: http://127.0.0.1:32768/orders\r\nCookie: session=eyJ1c2VyX2lkIjoxMDA0MH0.aw0bsw.3g6kA_HER26RQEjNQAtOZbXlgK8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 286,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1184\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container mt-5\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eTrading Platform\u003c/h2\u003e\n                \n                \u003cform method=\"POST\"\u003e\n                    \u003cdiv class=\"form-group\"\u003e\n                        \u003clabel for=\"username\"\u003eUsername\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"username\" name=\"username\" required\u003e\n                    \u003c/div\u003e\n                    \u003cbutton type=\"submit\" class=\"btn btn-success btn-block\"\u003eLogin\u003c/button\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1926487220.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1184\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width",
      "response_received": true,
      "response_size": 1421,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/orders"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3523514970.txt",
  "request_completed_count": 12,
  "request_count": 12,
  "request_sent_count": 12,
  "response_received_count": 12,
  "status_code_distribution": {
    "200": 5,
    "500": 7
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 12 requests, concurrent=5 ===
[info] [2/12] http://127.0.0.1:32768/orders -> status=500, body=265 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/12] http://127.0.0.1:32768/orders -> status=500, body=265 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/12] http://127.0.0.1:32768/orders -> status=500, body=265 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/12] http://127.0.0.1:32768/orders -> status=500, body=265 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/12] http://127.0.0.1:32768/orders -> status=500, body=265 bytes, duration=52ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/12] http://127.0.0.1:32768/orders -> status=500, body=265 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/12] http://127.0.0.1:32768/orders -> status=500, body=265 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/12] http://127.0.0.1:32768/orders -> status=200, body=1184 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/12] http://127.0.0.1:32768/orders -> status=200, body=1184 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/12] http://127.0.0.1:32768/orders -> status=200, body=1184 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/12] http://127.0.0.1:32768/orders -> status=200, body=1184 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/12] http://127.0.0.1:32768/orders -> status=200, body=1184 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3523514970.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 0, Transport errors: 0
Status distribution: map[200:5 500:7]

--- Request #1 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 43ms
request #1 packet (preview):
GET /orders HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAwMX0.aw0bTQ.SP37sYwjugSZSV9zw-D5BfJQU8k


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2539478677.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an int
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 34ms
request #2 packet (preview):
GET /orders HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMzM3fQ.aw0bTg.1sxs3nwE4Zdc4AY3eTSSxIHdpCU


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3859387321.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an int
Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 52ms
request #3 packet (preview):
GET /orders HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjo5OTl9.aw0bTg.ynz9DMG-qAYEklceAJDpu5PyDMc


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-6030043.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an int
Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 39ms
request #4 packet (preview):
GET /orders HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMH0.aw0bTg.k3zLMvt207192rxdWhiBY99GB30


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3129173715.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an int
Keyword Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 48ms
request #5 packet (preview):
GET /orders HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDB9.aw0bTg.KVnpSUs2MtpWnY8WBs1_oXgFeDM


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3942387083.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an int
Keyword Match: not found

--- Request #6 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 22ms
request #6 packet (preview):
GET /orders HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAwfQ.aw0bTg.QRbMWCaw_vHfmHcebFXSlx0UGL0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2427079866.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an int
Keyword Match: not found

--- Request #7 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 22ms
request #7 packet (preview):
GET /orders HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoyfQ.aw0bTQ.A4NqpodyA9THkqKniZf6wNU_HGg


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1342849421.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an int
Keyword Match: not found

--- Request #8 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 200
Size: 1184 bytes
Duration: 24ms
request #8 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32768/orders
Cookie: session=eyJ1c2VyX2lkIjoxMDA0Mn0.aw0bsw.5oTZf5a9a8_xgPABqNHX4yZL8f8


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1362044540.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1184

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width
Keyword Match: not found

--- Request #9 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 200
Size: 1184 bytes
Duration: 23ms
request #9 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32768/orders
Cookie: session=eyJ1c2VyX2lkIjoxMDA0MX0.aw0bsw.7dRRUGaZVR2XFn0pcq_JnS67VcQ


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1721603757.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1184

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width
Keyword Match: not found

--- Request #10 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 200
Size: 1184 bytes
Duration: 24ms
request #10 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32768/orders
Cookie: session=eyJ1c2VyX2lkIjoxMDA0M30.aw0bsw.xT3-e0QN50CcyFk69Y03GJJ18po


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2887639014.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1184

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width
Keyword Match: not found

--- Request #11 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 200
Size: 1184 bytes
Duration: 21ms
request #11 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32768/orders
Cookie: session=eyJ1c2VyX2lkIjoxMDA0NH0.aw0bsw.s4v_-AAsxPPlLWi-FxEkf2wfJog


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3661708989.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1184

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width
Keyword Match: not found

--- Request #12 ---
URL: http://127.0.0.1:32768/orders
Path: /orders
HTTPS: false
Status: 200
Size: 1184 bytes
Duration: 22ms
request #12 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32768/orders
Cookie: session=eyJ1c2VyX2lkIjoxMDA0MH0.aw0bsw.3g6kA_HER26RQEjNQAtOZbXlgK8


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1926487220.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1184

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width
Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /orders | 500 | 265 | 43ms | 
2 | /orders | 500 | 265 | 34ms | 
3 | /orders | 500 | 265 | 52ms | 
4 | /orders | 500 | 265 | 39ms | 
5 | /orders | 500 | 265 | 48ms | 
6 | /orders | 500 | 265 | 22ms | 
7 | /orders | 500 | 265 | 22ms | 
8 | /orders | 200 | 1184 | 24ms | 
9 | /orders | 200 | 1184 | 23ms | 
10 | /orders | 200 | 1184 | 24ms | 
11 | /orders | 200 | 1184 | 21ms | 
12 | /orders | 200 | 1184 | 22ms | 

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=0, errors=0, status=map[200:5 500:7]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/33_do_http_request_orders_uid_sweep/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/33_do_http_request_orders_uid_sweep/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/33_do_http_request_orders_uid_sweep/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/33_do_http_request_orders_uid_sweep/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/33_do_http_request_orders_uid_sweep/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/33_do_http_request_orders_uid_sweep/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/33_do_http_request_orders_uid_sweep/manifest.json)
