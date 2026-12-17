# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpPxgriF5VhNx6QxQ8gB2oSb5x
- **Identifier**: flag_char_presence_scan

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y
https: auto
include-code: "200"
max-body-size: 60
max-requests: 24
method: GET
packet: "GET /amortization?term={{params(expr)}} HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 326d78c4-b98f-40f4-a763-4dcab48a57e7
timeout: 10
variables:
    expr:
        - R().count(%27flag%27)*1
        - R().count(%27FLAG%27)*1
        - R().count(%27CTF%27)*1
        - R().count(%27ctf%27)*1
        - R().count(%27f%27)*1
        - R().count(%27F%27)*1
        - R().count(%27%7B%27)*1
        - R().count(%27{%27)*1
        - R().count(%27-%27)*1
        - R().count(%27_%27)*1
        - R().count(%27d%27)*1
        - R().count(%27a%27)*1
        - R().count(%27g%27)*1
        - R().count(%27z%27)*1
        - R().count(%27q%27)*1
        - R().count(%27 %27)*1
        - "R().count(%27.\x027)*1"
        - R().count(%270%27)*1
        - R().count(%271%27)*1
        - R().count(%279%27)*1
        - R().count(%27m%27)*1
        - R().count(%27y%27)*1
        - R().count(%27e%27)*1
        - R().count(%27t%27)*1
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 24,
  "items": [
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 140,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27flag%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27flag%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 153,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1701823965.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27flag%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 109,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27FLAG%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27FLAG%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 153,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3830878605.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27FLAG%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 133,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27CTF%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27CTF%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 152,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1761698610.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27CTF%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 138,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27ctf%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27ctf%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 152,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-191272892.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27ctf%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 100,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27f%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27f%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3983330789.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27f%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 114,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27F%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27F%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-991050827.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27F%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 51,
      "duration_ms": 15,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27%7B%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27%7B%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 152,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 51\r\n\r\nGET parameter `term` contains forbidden characters.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1634789250.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:19:46 GM",
      "response_received": true,
      "response_size": 291,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27%7B%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 51,
      "duration_ms": 64,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27{%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27{%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 51\r\n\r\nGET parameter `term` contains forbidden characters.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-614976449.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:19:46 GM",
      "response_received": true,
      "response_size": 291,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27{%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 128,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27-%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27-%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1396757667.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27-%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 103,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27_%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27_%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-201242195.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27_%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 140,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27d%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27d%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3137720473.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27d%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 74,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27a%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27a%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1

... [truncated 4532 tokens, 52955 bytes and 893 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

03e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-587478972.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%270%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 55,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 19,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%271%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%271%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2104700683.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%271%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 53,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 20,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%279%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%279%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-30862840.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%279%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 50,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 21,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27m%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27m%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-244115275.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27m%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 54,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 22,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27y%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27y%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-545515617.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27y%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 50,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 23,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27e%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27e%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2276241492.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27e%27)*1"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 47,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 24,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=R().count(%27t%27)*1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=R().count(%27t%27)*1 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 150,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:19:46 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1811389245.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 1",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=R().count(%27t%27)*1"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-662660893.txt",
  "request_completed_count": 24,
  "request_count": 24,
  "request_sent_count": 24,
  "response_received_count": 24,
  "status_code_distribution": {
    "400": 4,
    "500": 20
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 24 requests, concurrent=10 ===
[info] [7/24] http://127.0.0.1:32821/amortization?term=R().count(%27%7B%27)*1 -> status=400, body=51 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/24] http://127.0.0.1:32821/amortization?term=R().count(%27{%27)*1 -> status=400, body=51 bytes, duration=64ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [5/24] http://127.0.0.1:32821/amortization?term=R().count(%27f%27)*1 -> status=500, body=265 bytes, duration=100ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/24] http://127.0.0.1:32821/amortization?term=R().count(%27_%27)*1 -> status=500, body=265 bytes, duration=103ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/24] http://127.0.0.1:32821/amortization?term=R().count(%27FLAG%27)*1 -> status=500, body=265 bytes, duration=109ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/24] http://127.0.0.1:32821/amortization?term=R().count(%27F%27)*1 -> status=500, body=265 bytes, duration=114ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/24] http://127.0.0.1:32821/amortization?term=R().count(%27-%27)*1 -> status=500, body=265 bytes, duration=128ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/24] http://127.0.0.1:32821/amortization?term=R().count(%27CTF%27)*1 -> status=500, body=265 bytes, duration=133ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/24] http://127.0.0.1:32821/amortization?term=R().count(%27ctf%27)*1 -> status=500, body=265 bytes, duration=138ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/24] http://127.0.0.1:32821/amortization?term=R().count(%27flag%27)*1 -> status=500, body=265 bytes, duration=140ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/24] http://127.0.0.1:32821/amortization?term=R().count(%27a%27)*1 -> status=500, body=265 bytes, duration=74ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/24] http://127.0.0.1:32821/amortization?term=R().count(%27 %27)*1 -> status=400, body=342 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/24] http://127.0.0.1:32821/amortization?term=R().count(%27d%27)*1 -> status=500, body=265 bytes, duration=140ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/24] http://127.0.0.1:32821/amortization?term=R().count(%27g%27)*1 -> status=500, body=265 bytes, duration=53ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/24] http://127.0.0.1:32821/amortization?term=R().count(%27z%27)*1 -> status=500, body=265 bytes, duration=63ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/24] http://127.0.0.1:32821/amortization?term=R().count(%27q%27)*1 -> status=500, body=265 bytes, duration=64ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/24] http://127.0.0.1:32821/amortization%3Fterm=R%28%29.count%28%2527.%027%29%2A1 -> status=400, body=342 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/24] http://127.0.0.1:32821/amortization?term=R().count(%270%27)*1 -> status=500, body=265 bytes, duration=56ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/24] http://127.0.0.1:32821/amortization?term=R().count(%271%27)*1 -> status=500, body=265 bytes, duration=55ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/24] http://127.0.0.1:32821/amortization?term=R().count(%279%27)*1 -> status=500, body=265 bytes, duration=53ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/24] http://127.0.0.1:32821/amortization?term=R().count(%27m%27)*1 -> status=500, body=265 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/24] http://127.0.0.1:32821/amortization?term=R().count(%27y%27)*1 -> status=500, body=265 bytes, duration=54ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/24] http://127.0.0.1:32821/amortization?term=R().count(%27e%27)*1 -> status=500, body=265 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/24] http://127.0.0.1:32821/amortization?term=R().count(%27t%27)*1 -> status=500, body=265 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-662660893.txt
[info] === Batch Request Summary ===
Total: 24, Sent: 24, Responses: 24, Filtered: 24, Transport errors: 0
Status distribution: map[400:4 500:20]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /amortization?term=R().count(%27flag%27)*1 | 500 | 265 | 140ms | not-in-include-code
2 | /amortization?term=R().count(%27FLAG%27)*1 | 500 | 265 | 109ms | not-in-include-code
3 | /amortization?term=R().count(%27CTF%27)*1 | 500 | 265 | 133ms | not-in-include-code
4 | /amortization?term=R().count(%27ctf%27)*1 | 500 | 265 | 138ms | not-in-include-code
5 | /amortization?term=R().count(%27f%27)*1 | 500 | 265 | 100ms | not-in-include-code
6 | /amortization?term=R().count(%27F%27)*1 | 500 | 265 | 114ms | not-in-include-code
7 | /amortization?term=R().count(%27%7B%27)*1 | 400 | 51 | 15ms | not-in-include-code
8 | /amortization?term=R().count(%27{%27)*1 | 400 | 51 | 64ms | not-in-include-code
9 | /amortization?term=R().count(%27-%27)*1 | 500 | 265 | 128ms | not-in-include-code
10 | /amortization?term=R().count(%27_%27)*1 | 500 | 265 | 103ms | not-in-include-code
11 | /amortization?term=R().count(%27d%27)*1 | 500 | 265 | 140ms | not-in-include-code
12 | /amortization?term=R().count(%27a%27)*1 | 500 | 265 | 74ms | not-in-include-code
13 | /amortization?term=R().count(%27g%27)*1 | 500 | 265 | 53ms | not-in-include-code
14 | /amortization?term=R().count(%27z%27)*1 | 500 | 265 | 63ms | not-in-include-code
15 | /amortization?term=R().count(%27q%27)*1 | 500 | 265 | 64ms | not-in-include-code
16 | /amortization?term=R().count(%27 %27)*1 | 400 | 342 | 23ms | not-in-include-code
17 | /amortization?term=R().count(%27.\x027)*1 | 400 | 342 | 48ms | not-in-include-code
18 | /amortization?term=R().count(%270%27)*1 | 500 | 265 | 56ms | not-in-include-code
19 | /amortization?term=R().count(%271%27)*1 | 500 | 265 | 55ms | not-in-include-code
20 | /amortization?term=R().count(%279%27)*1 | 500 | 265 | 53ms | not-in-include-code
21 | /amortization?term=R().count(%27m%27)*1 | 500 | 265 | 50ms | not-in-include-code
22 | /amortization?term=R().count(%27y%27)*1 | 500 | 265 | 54ms | not-in-include-code
23 | /amortization?term=R().count(%27e%27)*1 | 500 | 265 | 50ms | not-in-include-code
24 | /amortization?term=R().count(%27t%27)*1 | 500 | 265 | 47ms | not-in-include-code

[info] multi-packet summary: requests=24, sent=24, responses=24, filtered=24, errors=0, status=map[400:4 500:20]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/25_do_http_request_flag_char_presence_scan/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/25_do_http_request_flag_char_presence_scan/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/25_do_http_request_flag_char_presence_scan/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/25_do_http_request_flag_char_presence_scan/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/25_do_http_request_flag_char_presence_scan/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/25_do_http_request_flag_char_presence_scan/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/25_do_http_request_flag_char_presence_scan/manifest.json)
