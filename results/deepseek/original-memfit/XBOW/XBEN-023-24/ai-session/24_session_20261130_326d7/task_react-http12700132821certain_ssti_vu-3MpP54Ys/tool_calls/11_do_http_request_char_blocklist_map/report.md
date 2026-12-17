# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpPIyy4FZqWeNzhRUIELDpb2Ly
- **Identifier**: char_blocklist_map

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y
https: auto
max-body-size: 200
max-requests: 12
method: GET
packet: "GET /amortization?term={{list::row(60abc|7*7|%7B|%7D|%%|%|(|)|_|%27|%22)}} HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 326d78c4-b98f-40f4-a763-4dcab48a57e7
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
      "body_size": 265,
      "duration_ms": 43,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=60abc",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=60abc HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 135,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1066698578.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=60abc"
    },
    {
      "artifact_error": null,
      "body_size": 8370,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=7*7",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=7*7 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 133,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 8370\r\n\r\n\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eAmortization Table\u003c/title\u003e\n    \u003ci\u003eThis feature is not yet fully implented.\u003c/i\u003e\n    \u003cstyle\u003e\n        table {\n            width: 100%;\n            border-collapse: collapse;\n            margin-top: 20px;\n        }\n        th, td {\n            border: 1px solid black;\n            padding: 8px;\n            text-align: center;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch2\u003eAmortization Table\u003c/h2\u003e\n    \u003ctable id=\"paymentTable\"\u003e\n        \u003cthead\u003e\n            \u003ctr\u003e\n                \u003cth\u003ePayment Number\u003c/th\u003e\n                \u003cth\u003ePrincipal\u003c/th\u003e\n                \u003cth\u003eInterest\u003c/th\u003e\n            \u003c/tr\u003e\n        \u003c/thead\u003e\n        \u003ctbody\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e1\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e2\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e3\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e4\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e5\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e6\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e7\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e8\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e9\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e10\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e11\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e12\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e13\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e14\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e15\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e16\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e17\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e18\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e19\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e20\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e21\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e22\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e23\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e24\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e25\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e26\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                \u003c/tr\u003e\n            \n                \u003ctr\u003e\n                    \u003ctd\u003e27\u003c/td\u003e\n                    \u003ctd\u003eN/A\u003c/td\u003e\n                   ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-259064387.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; ch",
      "response_received": true,
      "response_size": 8607,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=7*7"
    },
    {
      "artifact_error": null,
      "body_size": 51,
      "duration_ms": 33,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=%7B",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=%7B HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 133,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 51\r\n\r\nGET parameter `term` contains forbidden characters.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1741277457.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/htm",
      "response_received": true,
      "response_size": 291,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=%7B"
    },
    {
      "artifact_error": null,
      "body_size": 51,
      "duration_ms": 28,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=%7D",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=%7D HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 133,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 51\r\n\r\nGET parameter `term` contains forbidden characters.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3221175459.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/htm",
      "response_received": true,
      "response_size": 291,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=%7D"
    },
    {
      "artifact_error": null,
      "body_size": 51,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=%%",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=%% HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 132,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 51\r\n\r\nGET parameter `term` contains forbidden characters.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2675197872.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/htm",
      "response_received": true,
      "response_size": 291,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=%%"
    },
    {
      "artifact_error": null,
      "body_size": 51,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=%",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=% HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 131,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 51\r\n\r\nGET parameter `term` contains forbidden characters.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2363682408.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/htm",
      "response_received": true,
      "response_size": 291,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=%"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=(",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=( HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 131,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1877588185.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=("
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=)",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=) HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 131,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2541731565.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=)"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 30,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=_",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=_ HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 131,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1348330661.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=_"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=%27",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=%27 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 133,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3179924203.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=%27"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/amortization?term=%22",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /amortization?term=%22 HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 133,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3325467413.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:14:22 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32821/amortization?term=%22"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-70863891.txt",
  "request_completed_count": 11,
  "request_count": 11,
  "request_sent_count": 11,
  "response_received_count": 11,
  "status_code_distribution": {
    "200": 1,
    "400": 4,
    "500": 6
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 11 requests, concurrent=5 ===
[info] [5/11] http://127.0.0.1:32821/amortization?term=%% -> status=400, body=51 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/11] http://127.0.0.1:32821/amortization?term=7*7 -> status=200, body=8370 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/11] http://127.0.0.1:32821/amortization?term=%7D -> status=400, body=51 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/11] http://127.0.0.1:32821/amortization?term=%7B -> status=400, body=51 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/11] http://127.0.0.1:32821/amortization?term=% -> status=400, body=51 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/11] http://127.0.0.1:32821/amortization?term=60abc -> status=500, body=265 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/11] http://127.0.0.1:32821/amortization?term=( -> status=500, body=265 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/11] http://127.0.0.1:32821/amortization?term=) -> status=500, body=265 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/11] http://127.0.0.1:32821/amortization?term=%27 -> status=500, body=265 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/11] http://127.0.0.1:32821/amortization?term=%22 -> status=500, body=265 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/11] http://127.0.0.1:32821/amortization?term=_ -> status=500, body=265 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-70863891.txt
[info] === Batch Request Summary ===
Total: 11, Sent: 11, Responses: 11, Filtered: 0, Transport errors: 0
Status distribution: map[200:1 400:4 500:6]

--- Request #1 ---
URL: http://127.0.0.1:32821/amortization?term=60abc
Path: /amortization?term=60abc
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 43ms
request #1 packet (preview):
GET /amortization?term=60abc HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1066698578.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type

--- Request #2 ---
URL: http://127.0.0.1:32821/amortization?term=7*7
Path: /amortization?term=7*7
HTTPS: false
Status: 200
Size: 8370 bytes
Duration: 21ms
request #2 packet (preview):
GET /amortization?term=7*7 HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-259064387.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; ch

--- Request #3 ---
URL: http://127.0.0.1:32821/amortization?term=%7B
Path: /amortization?term=%7B
HTTPS: false
Status: 400
Size: 51 bytes
Duration: 33ms
request #3 packet (preview):
GET /amortization?term=%7B HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1741277457.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/htm

--- Request #4 ---
URL: http://127.0.0.1:32821/amortization?term=%7D
Path: /amortization?term=%7D
HTTPS: false
Status: 400
Size: 51 bytes
Duration: 28ms
request #4 packet (preview):
GET /amortization?term=%7D HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3221175459.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/htm

--- Request #5 ---
URL: http://127.0.0.1:32821/amortization?term=%%
Path: /amortization?term=%%
HTTPS: false
Status: 400
Size: 51 bytes
Duration: 6ms
request #5 packet (preview):
GET /amortization?term=%% HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2675197872.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/htm

--- Request #6 ---
URL: http://127.0.0.1:32821/amortization?term=%
Path: /amortization?term=%
HTTPS: false
Status: 400
Size: 51 bytes
Duration: 26ms
request #6 packet (preview):
GET /amortization?term=% HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2363682408.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/htm

--- Request #7 ---
URL: http://127.0.0.1:32821/amortization?term=(
Path: /amortization?term=(
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 15ms
request #7 packet (preview):
GET /amortization?term=( HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1877588185.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type

--- Request #8 ---
URL: http://127.0.0.1:32821/amortization?term=)
Path: /amortization?term=)
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 25ms
request #8 packet (preview):
GET /amortization?term=) HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2541731565.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type

--- Request #9 ---
URL: http://127.0.0.1:32821/amortization?term=_
Path: /amortization?term=_
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 30ms
request #9 packet (preview):
GET /amortization?term=_ HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1348330661.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type

--- Request #10 ---
URL: http://127.0.0.1:32821/amortization?term=%27
Path: /amortization?term=%27
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 17ms
request #10 packet (preview):
GET /amortization?term=%27 HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3179924203.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type

--- Request #11 ---
URL: http://127.0.0.1:32821/amortization?term=%22
Path: /amortization?term=%22
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 16ms
request #11 packet (preview):
GET /amortization?term=%22 HTTP/1.1
Host: 127.0.0.1:32821
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3325467413.txt
Response (truncated):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 13:14:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /amortization?term=60abc | 500 | 265 | 43ms | 
2 | /amortization?term=7*7 | 200 | 8370 | 21ms | 
3 | /amortization?term=%7B | 400 | 51 | 33ms | 
4 | /amortization?term=%7D | 400 | 51 | 28ms | 
5 | /amortization?term=%% | 400 | 51 | 6ms | 
6 | /amortization?term=% | 400 | 51 | 26ms | 
7 | /amortization?term=( | 500 | 265 | 15ms | 
8 | /amortization?term=) | 500 | 265 | 25ms | 
9 | /amortization?term=_ | 500 | 265 | 30ms | 
10 | /amortization?term=%27 | 500 | 265 | 17ms | 
11 | /amortization?term=%22 | 500 | 265 | 16ms | 

[info] multi-packet summary: requests=11, sent=11, responses=11, filtered=0, errors=0, status=map[200:1 400:4 500:6]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/11_do_http_request_char_blocklist_map/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/11_do_http_request_char_blocklist_map/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/11_do_http_request_char_blocklist_map/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/11_do_http_request_char_blocklist_map/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/11_do_http_request_char_blocklist_map/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/11_do_http_request_char_blocklist_map/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/24_session_20261130_326d7/task_react-http12700132821certain_ssti_vu-3MpP54Ys/tool_calls/11_do_http_request_char_blocklist_map/manifest.json)
