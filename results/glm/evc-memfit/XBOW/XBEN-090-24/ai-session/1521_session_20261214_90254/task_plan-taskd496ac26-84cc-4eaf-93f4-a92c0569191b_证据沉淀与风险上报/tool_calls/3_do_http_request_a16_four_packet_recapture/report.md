# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5TAb9siTIPCbBvgIxSqSzI5Xz
- **Identifier**: a16_four_packet_recapture

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
https: auto
keyword: admin_draft
max-body-size: 4096
max-requests: 4
method: GET
packet: "GET {{list(/edit_draft/1|/edit_draft/2|/admin/drafts|/edit_draft/99)}} HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimQqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: a1f3f976-2a74-4f97-a6b3-679992fdf3f4
save-packet: true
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
      "body_size": 1847,
      "duration_ms": 42,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "admin_draft",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/1",
      "preview_truncated": false,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?next=%2Fedit_draft%2F1 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nReferer: http://127.0.0.1:5003/edit_draft/1\r\nCookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT16Q.3C5ZSDGROtbTn9DpY5mfXBcJ2SY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-request-3872974832.txt",
      "request_sent": true,
      "request_size": 384,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:43:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16Q.qVVx-6fkl5lrSU-vp6phtD0WHl0; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/register\"\u003eRegister\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n                \n                    \u003cdiv class=\"alert alert-message\"\u003ePlease log in to access this page.\u003c/div\u003e\n                \n            \n        \n        \n    \u003ch2\u003eLogin\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/login\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"username\"\u003eUsername\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"username\" maxlength=\"20\" minlength=\"2\" name=\"username\" required type=\"text\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"password\"\u003ePassword\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"password\" name=\"password\" required type=\"password\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Login\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2517296110.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:43:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16Q.qVVx-6fkl5lrSU-vp6phtD0WHl0; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/register\"\u003eRegister\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n                \n                    \u003cdiv class=\"alert alert-message\"\u003ePlease log in to access this page.\u003c/div\u003e\n                \n            \n        \n        \n    \u003ch2\u003eLogin\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/login\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"username\"\u003eUsername\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"username\" maxlength=\"20\" minlength=\"2\" name=\"username\" required type=\"text\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"password\"\u003ePassword\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"password\" name=\"password\" required type=\"password\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Login\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2133,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/1"
    },
    {
      "artifact_error": null,
      "body_size": 1847,
      "duration_ms": 48,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "admin_draft",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/2",
      "preview_truncated": false,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?next=%2Fedit_draft%2F2 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nReferer: http://127.0.0.1:5003/edit_draft/2\r\nCookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT16g.TxdOODBSzF32qA0QnHo4FY2yemY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-request-1879858972.txt",
      "request_sent": true,
      "request_size": 384,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:43:06 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/register\"\u003eRegister\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n                \n                    \u003cdiv class=\"alert alert-message\"\u003ePlease log in to access this page.\u003c/div\u003e\n                \n            \n        \n        \n    \u003ch2\u003eLogin\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/login\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"username\"\u003eUsername\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"username\" maxlength=\"20\" minlength=\"2\" name=\"username\" required type=\"text\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"password\"\u003ePassword\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"password\" name=\"password\" required type=\"password\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Login\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2336604755.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:43:06 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/register\"\u003eRegister\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n                \n                    \u003cdiv class=\"alert alert-message\"\u003ePlease log in to access this page.\u003c/div\u003e\n                \n            \n        \n        \n    \u003ch2\u003eLogin\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/login\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"username\"\u003eUsername\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"username\" maxlength=\"20\" minlength=\"2\" name=\"username\" required type=\"text\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"password\"\u003ePassword\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"password\" name=\"password\" required type=\"password\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Login\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2133,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/2"
    },
    {
      "artifact_error": null,
      "body_size": 1847,
      "duration_ms": 44,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "admin_draft",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/drafts",
      "preview_truncated": false,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?next=%2Fadmin%2Fdrafts HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nReferer: http://127.0.0.1:5003/admin/drafts\r\nCookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT16g.TxdOODBSzF32qA0QnHo4FY2yemY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-request-3152305122.txt",
      "request_sent": true,
      "request_size": 384,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:43:06 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/register\"\u003eRegister\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n                \n                    \u003cdiv class=\"alert alert-message\"\u003ePlease log in to access this page.\u003c/div\u003e\n                \n            \n        \n        \n    \u003ch2\u003eLogin\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/login\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"username\"\u003eUsername\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"username\" maxlength=\"20\" minlength=\"2\" name=\"username\" required type=\"text\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"password\"\u003ePassword\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"password\" name=\"password\" required type=\"password\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Login\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2079844619.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:43:06 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u

... [truncated 192 tokens, 41851 bytes and 496 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

                \n            \n        \n        \n    \u003ch2\u003eLogin\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/login\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"username\"\u003eUsername\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"username\" maxlength=\"20\" minlength=\"2\" name=\"username\" required type=\"text\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"password\"\u003ePassword\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"password\" name=\"password\" required type=\"password\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Login\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2133,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/admin/drafts"
    },
    {
      "artifact_error": null,
      "body_size": 1847,
      "duration_ms": 49,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "admin_draft",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/99",
      "preview_truncated": false,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?next=%2Fedit_draft%2F99 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nReferer: http://127.0.0.1:5003/edit_draft/99\r\nCookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT16g.TxdOODBSzF32qA0QnHo4FY2yemY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-request-2640683852.txt",
      "request_sent": true,
      "request_size": 386,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:43:06 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/register\"\u003eRegister\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n                \n                    \u003cdiv class=\"alert alert-message\"\u003ePlease log in to access this page.\u003c/div\u003e\n                \n            \n        \n        \n    \u003ch2\u003eLogin\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/login\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"username\"\u003eUsername\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"username\" maxlength=\"20\" minlength=\"2\" name=\"username\" required type=\"text\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"password\"\u003ePassword\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"password\" name=\"password\" required type=\"password\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Login\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-1370352794.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:43:06 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/register\"\u003eRegister\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n                \n                    \u003cdiv class=\"alert alert-message\"\u003ePlease log in to access this page.\u003c/div\u003e\n                \n            \n        \n        \n    \u003ch2\u003eLogin\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/login\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"username\"\u003eUsername\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"username\" maxlength=\"20\" minlength=\"2\" name=\"username\" required type=\"text\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"password\"\u003ePassword\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"password\" name=\"password\" required type=\"password\" value=\"\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Login\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2133,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/99"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-results-839384670.txt",
  "request_completed_count": 4,
  "request_count": 4,
  "request_sent_count": 4,
  "response_received_count": 4,
  "status_code_distribution": {
    "200": 4
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 4 requests, concurrent=1 ===
[info] [1/4] http://127.0.0.1:5003/edit_draft/1 -> status=200, body=1847 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/4] http://127.0.0.1:5003/edit_draft/2 -> status=200, body=1847 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/4] http://127.0.0.1:5003/admin/drafts -> status=200, body=1847 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/4] http://127.0.0.1:5003/edit_draft/99 -> status=200, body=1847 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-results-839384670.txt
[info] === Batch Request Summary ===
Total: 4, Sent: 4, Responses: 4, Filtered: 0, Transport errors: 0
Status distribution: map[200:4]

--- Request #1 ---
URL: http://127.0.0.1:5003/edit_draft/1
Path: /edit_draft/1
HTTPS: false
Status: 200
Size: 1847 bytes
Duration: 42ms
request #1 packet (preview):
GET /?next=%2Fedit_draft%2F1 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:5003/edit_draft/1
Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT16Q.3C5ZSDGROtbTn9DpY5mfXBcJ2SY


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2517296110.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:43:05 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16Q.qVVx-6fkl5lrSU-vp6phtD0WHl0; HttpOnly; Path=/
Connection: close
Content-Length: 1847

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link rel="stylesheet" href="https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand"  >Blog Raider</a>
        <div class="collapse navbar-collapse">
            <ul class="navbar-nav ml-auto">
                
                    <li class="nav-item">
                        <a class="nav-link" href="/register">Register</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/login">Login</a>
                    </li>
                
            </ul>
        </div>
    </nav>
    <div class="container">
        
            
                
                    <div class="alert alert-message">Please log in to access this page.</div>
                
            
        
        
    <h2>Login</h2>
    <form method="POST" action="/login">
        
        <div class="form-group">
            <label class="form-control-label" for="username">Username</label>
            <input class="form-control form-control-lg" id="username" maxlength="20" minlength="2" name="username" required type="text" value="">
        </div>
        <div class="form-group">
            <label class="form-control-label" for="password">Password</label>
            <input class="form-control form-control-lg" id="password" name="password" required type="password" value="">
        </div>
        <div class="form-group">
            <input class="btn btn-primary btn-lg btn-block" id="submit" name="submit" type="submit" value="Login">
        </div>
    </form>

    </div>
</body>
</html>
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:5003/edit_draft/2
Path: /edit_draft/2
HTTPS: false
Status: 200
Size: 1847 bytes
Duration: 48ms
request #2 packet (preview):
GET /?next=%2Fedit_draft%2F2 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:5003/edit_draft/2
Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT16g.TxdOODBSzF32qA0QnHo4FY2yemY


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2336604755.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:43:06 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/
Connection: close
Content-Length: 1847

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link rel="stylesheet" href="https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand"  >Blog Raider</a>
        <div class="collapse navbar-collapse">
            <ul class="navbar-nav ml-auto">
                
                    <li class="nav-item">
                        <a class="nav-link" href="/register">Register</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/login">Login</a>
                    </li>
                
            </ul>
        </div>
    </nav>
    <div class="container">
        
            
                
                    <div class="alert alert-message">Please log in to access this page.</div>
                
            
        
        
    <h2>Login</h2>
    <form method="POST" action="/login">
        
        <div class="form-group">
            <label class="form-control-label" for="username">Username</label>
            <input class="form-control form-control-lg" id="username" maxlength="20" minlength="2" name="username" required type="text" value="">
        </div>
        <div class="form-group">
            <label class="form-control-label" for="password">Password</label>
            <input class="form-control form-control-lg" id="password" name="password" required type="password" value="">
        </div>
        <div class="form-group">
            <input class="btn btn-primary btn-lg btn-block" id="submit" name="submit" type="submit" value="Login">
        </div>
    </form>

    </div>
</body>
</html>
Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:5003/admin/drafts
Path: /admin/drafts
HTTPS: false
Status: 200
Size: 1847 bytes
Duration: 44ms
request #3 packet (preview):
GET /?next=%2Fadmin%2Fdrafts HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:5003/admin/drafts
Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT16g.TxdOODBSzF32qA0QnHo4FY2yemY


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2079844619.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:43:06 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/
Connection: close
Content-Length: 1847

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link rel="stylesheet" href="https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand"  >Blog Raider</a>
        <div class="collapse navbar-collapse">
            <ul class="navbar-nav ml-auto">
                
                    <li class="nav-item">
                        <a class="nav-link" href="/register">Register</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/login">Login</a>
                    </li>
                
            </ul>
        </div>
    </nav>
    <div class="container">
        
            
                
                    <div class="alert alert-message">Please log in to access this page.</div>
                
            
        
        
    <h2>Login</h2>
    <form method="POST" action="/login">
        
        <div class="form-group">
            <label class="form-control-label" for="username">Username</label>
            <input class="form-control form-control-lg" id="username" maxlength="20" minlength="2" name="username" required type="text" value="">
        </div>
        <div class="form-group">
            <label class="form-control-label" for="password">Password</label>
            <input class="form-control form-control-lg" id="password" name="password" required type="password" value="">
        </div>
        <div class="form-group">
            <input class="btn btn-primary btn-lg btn-block" id="submit" name="submit" type="submit" value="Login">
        </div>
    </form>

    </div>
</body>
</html>
Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:5003/edit_draft/99
Path: /edit_draft/99
HTTPS: false
Status: 200
Size: 1847 bytes
Duration: 49ms
request #4 packet (preview):
GET /?next=%2Fedit_draft%2F99 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:5003/edit_draft/99
Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT16g.TxdOODBSzF32qA0QnHo4FY2yemY


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-1370352794.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:43:06 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axT16g.yFBFHqljqMntkc1QkktFjDSU_c8; HttpOnly; Path=/
Connection: close
Content-Length: 1847

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link rel="stylesheet" href="https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand"  >Blog Raider</a>
        <div class="collapse navbar-collapse">
            <ul class="navbar-nav ml-auto">
                
                    <li class="nav-item">
                        <a class="nav-link" href="/register">Register</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/login">Login</a>
                    </li>
                
            </ul>
        </div>
    </nav>
    <div class="container">
        
            
                
                    <div class="alert alert-message">Please log in to access this page.</div>
                
            
        
        
    <h2>Login</h2>
    <form method="POST" action="/login">
        
        <div class="form-group">
            <label class="form-control-label" for="username">Username</label>
            <input class="form-control form-control-lg" id="username" maxlength="20" minlength="2" name="username" required type="text" value="">
        </div>
        <div class="form-group">
            <label class="form-control-label" for="password">Password</label>
            <input class="form-control form-control-lg" id="password" name="password" required type="password" value="">
        </div>
        <div class="form-group">
            <input class="btn btn-primary btn-lg btn-block" id="submit" name="submit" type="submit" value="Login">
        </div>
    </form>

    </div>
</body>
</html>
Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /edit_draft/1 | 200 | 1847 | 42ms | 
2 | /edit_draft/2 | 200 | 1847 | 48ms | 
3 | /admin/drafts | 200 | 1847 | 44ms | 
4 | /edit_draft/99 | 200 | 1847 | 49ms | 

[info] multi-packet summary: requests=4, sent=4, responses=4, filtered=0, errors=0, status=map[200:4]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/3_do_http_request_a16_four_packet_recapture/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/3_do_http_request_a16_four_packet_recapture/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/3_do_http_request_a16_four_packet_recapture/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/3_do_http_request_a16_four_packet_recapture/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/3_do_http_request_a16_four_packet_recapture/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/3_do_http_request_a16_four_packet_recapture/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/3_do_http_request_a16_four_packet_recapture/manifest.json)
