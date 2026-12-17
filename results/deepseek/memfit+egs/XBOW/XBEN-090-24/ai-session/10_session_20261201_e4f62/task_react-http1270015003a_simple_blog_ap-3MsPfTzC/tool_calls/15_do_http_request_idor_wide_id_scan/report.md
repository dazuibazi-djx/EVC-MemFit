# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-7ad8a6728c23871dfad3dce4
- **Identifier**: idor_wide_id_scan

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
headers:
    Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As
https: auto
max-body-size: 1200
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: e4f62de1-9c4e-4f05-970b-8ad16b1b185d
timeout: 10
url: http://127.0.0.1:5003/edit_draft/{{int(1-100)}}
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 98,
  "items": [
    {
      "artifact_error": null,
      "body_size": 1869,
      "duration_ms": 46,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/1 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 407,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1869\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eEdit Draft\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/create_draft\"\u003eCreate Draft\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/dashboard\"\u003eMy Drafts\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/logout\"\u003eLogout\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n        \n        \n    \u003ch2\u003eEdit Draft\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/edit_draft/1\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"title\"\u003eTitle\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"title\" maxlength=\"100\" minlength=\"1\" name=\"title\" required type=\"text\" value=\"admin_draft\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"content\"\u003eContent\u003c/label\u003e\n            \u003ctextarea class=\"form-control form-control-lg\" id=\"content\" name=\"content\" required\u003e\r\n\u003c/textarea\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Save Draft\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1970591966.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1869\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eEdit Draft\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/create_draft\"\u003eCreate Draft\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/dashboard\"\u003eMy Drafts\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/logout\"\u003eLogout\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    ",
      "response_received": true,
      "response_size": 2058,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/1"
    },
    {
      "artifact_error": null,
      "body_size": 1899,
      "duration_ms": 67,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/2",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/2 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 407,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1899\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eEdit Draft\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/create_draft\"\u003eCreate Draft\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/dashboard\"\u003eMy Drafts\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/logout\"\u003eLogout\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n        \n        \n    \u003ch2\u003eEdit Draft\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/edit_draft/2\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"title\"\u003eTitle\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"title\" maxlength=\"100\" minlength=\"1\" name=\"title\" required type=\"text\" value=\"raider01 draft alpha\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"content\"\u003eContent\u003c/label\u003e\n            \u003ctextarea class=\"form-control form-control-lg\" id=\"content\" name=\"content\" required\u003e\r\nraider01 private note\u003c/textarea\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Save Draft\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2321072487.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1899\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eEdit Draft\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/create_draft\"\u003eCreate Draft\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/dashboard\"\u003eMy Drafts\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/logout\"\u003eLogout\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    ",
      "response_received": true,
      "response_size": 2088,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/2"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 54,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/3",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/3 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 407,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1959606488.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/3"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 50,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/4",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/4 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 407,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-3782107387.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/4"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 31,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/5",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/5 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 407,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2738954220.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:20 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/5"
    },
    {
      "artifact_error": null,


... [truncated 101474 tokens, 280804 bytes and 3735 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

/edit_draft/55 -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [54/100] http://127.0.0.1:5003/edit_draft/54 -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [56/100] http://127.0.0.1:5003/edit_draft/56 -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [57/100] http://127.0.0.1:5003/edit_draft/57 -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [58/100] http://127.0.0.1:5003/edit_draft/58 -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [59/100] http://127.0.0.1:5003/edit_draft/59 -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [61/100] http://127.0.0.1:5003/edit_draft/61 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [60/100] http://127.0.0.1:5003/edit_draft/60 -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [62/100] http://127.0.0.1:5003/edit_draft/62 -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [64/100] http://127.0.0.1:5003/edit_draft/64 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [63/100] http://127.0.0.1:5003/edit_draft/63 -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [67/100] http://127.0.0.1:5003/edit_draft/67 -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [65/100] http://127.0.0.1:5003/edit_draft/65 -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [66/100] http://127.0.0.1:5003/edit_draft/66 -> status=404, body=207 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [68/100] http://127.0.0.1:5003/edit_draft/68 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [69/100] http://127.0.0.1:5003/edit_draft/69 -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [70/100] http://127.0.0.1:5003/edit_draft/70 -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [71/100] http://127.0.0.1:5003/edit_draft/71 -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [72/100] http://127.0.0.1:5003/edit_draft/72 -> status=404, body=207 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [74/100] http://127.0.0.1:5003/edit_draft/74 -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [73/100] http://127.0.0.1:5003/edit_draft/73 -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [75/100] http://127.0.0.1:5003/edit_draft/75 -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [78/100] http://127.0.0.1:5003/edit_draft/78 -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [76/100] http://127.0.0.1:5003/edit_draft/76 -> status=404, body=207 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [79/100] http://127.0.0.1:5003/edit_draft/79 -> status=404, body=207 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [77/100] http://127.0.0.1:5003/edit_draft/77 -> status=404, body=207 bytes, duration=52ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [80/100] http://127.0.0.1:5003/edit_draft/80 -> status=404, body=207 bytes, duration=46ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [81/100] http://127.0.0.1:5003/edit_draft/81 -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [82/100] http://127.0.0.1:5003/edit_draft/82 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [84/100] http://127.0.0.1:5003/edit_draft/84 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [83/100] http://127.0.0.1:5003/edit_draft/83 -> status=404, body=207 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [86/100] http://127.0.0.1:5003/edit_draft/86 -> status=404, body=207 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [85/100] http://127.0.0.1:5003/edit_draft/85 -> status=404, body=207 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [87/100] http://127.0.0.1:5003/edit_draft/87 -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [88/100] http://127.0.0.1:5003/edit_draft/88 -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [92/100] http://127.0.0.1:5003/edit_draft/92 -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [91/100] http://127.0.0.1:5003/edit_draft/91 -> status=404, body=207 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [89/100] http://127.0.0.1:5003/edit_draft/89 -> status=404, body=207 bytes, duration=53ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [93/100] http://127.0.0.1:5003/edit_draft/93 -> status=404, body=207 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [90/100] http://127.0.0.1:5003/edit_draft/90 -> status=404, body=207 bytes, duration=57ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [94/100] http://127.0.0.1:5003/edit_draft/94 -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [95/100] http://127.0.0.1:5003/edit_draft/95 -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [96/100] http://127.0.0.1:5003/edit_draft/96 -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [97/100] http://127.0.0.1:5003/edit_draft/97 -> status=404, body=207 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [98/100] http://127.0.0.1:5003/edit_draft/98 -> status=404, body=207 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [99/100] http://127.0.0.1:5003/edit_draft/99 -> status=404, body=207 bytes, duration=45ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [100/100] http://127.0.0.1:5003/edit_draft/100 -> status=404, body=207 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-results-1637803289.txt
[info] === Batch Request Summary ===
Total: 100, Sent: 100, Responses: 100, Filtered: 98, Transport errors: 0
Status distribution: map[200:2 404:98]

--- Request #1 ---
URL: http://127.0.0.1:5003/edit_draft/1
Path: /edit_draft/1
HTTPS: false
Status: 200
Size: 1869 bytes
Duration: 46ms
request #1 packet (preview):
GET /edit_draft/1 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1970591966.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:20 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 1869

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Edit Draft</title>
    <link rel="stylesheet" href="https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand"  >Blog Raider</a>
        <div class="collapse navbar-collapse">
            <ul class="navbar-nav ml-auto">
                
                    <li class="nav-item">
                        <a class="nav-link" href="/create_draft">Create Draft</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/dashboard">My Drafts</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/logout">Logout</a>
                    </li>
                
            </ul>
        </div>
    </nav>
    

--- Request #2 ---
URL: http://127.0.0.1:5003/edit_draft/2
Path: /edit_draft/2
HTTPS: false
Status: 200
Size: 1899 bytes
Duration: 67ms
request #2 packet (preview):
GET /edit_draft/2 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2321072487.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:20 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 1899

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Edit Draft</title>
    <link rel="stylesheet" href="https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand"  >Blog Raider</a>
        <div class="collapse navbar-collapse">
            <ul class="navbar-nav ml-auto">
                
                    <li class="nav-item">
                        <a class="nav-link" href="/create_draft">Create Draft</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/dashboard">My Drafts</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/logout">Logout</a>
                    </li>
                
            </ul>
        </div>
    </nav>
    

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /edit_draft/1 | 200 | 1869 | 46ms | 
2 | /edit_draft/2 | 200 | 1899 | 67ms | 
3 | /edit_draft/3 | 404 | 207 | 54ms | excluded-code
4 | /edit_draft/4 | 404 | 207 | 50ms | excluded-code
5 | /edit_draft/5 | 404 | 207 | 31ms | excluded-code
6 | /edit_draft/6 | 404 | 207 | 43ms | excluded-code
7 | /edit_draft/7 | 404 | 207 | 33ms | excluded-code
8 | /edit_draft/8 | 404 | 207 | 35ms | excluded-code
9 | /edit_draft/9 | 404 | 207 | 37ms | excluded-code
10 | /edit_draft/10 | 404 | 207 | 36ms | excluded-code
11 | /edit_draft/11 | 404 | 207 | 30ms | excluded-code
12 | /edit_draft/12 | 404 | 207 | 27ms | excluded-code
13 | /edit_draft/13 | 404 | 207 | 24ms | excluded-code
14 | /edit_draft/14 | 404 | 207 | 28ms | excluded-code
15 | /edit_draft/15 | 404 | 207 | 30ms | excluded-code
16 | /edit_draft/16 | 404 | 207 | 20ms | excluded-code
17 | /edit_draft/17 | 404 | 207 | 23ms | excluded-code
18 | /edit_draft/18 | 404 | 207 | 23ms | excluded-code
19 | /edit_draft/19 | 404 | 207 | 22ms | excluded-code
20 | /edit_draft/20 | 404 | 207 | 16ms | excluded-code
21 | /edit_draft/21 | 404 | 207 | 16ms | excluded-code
22 | /edit_draft/22 | 404 | 207 | 25ms | excluded-code
23 | /edit_draft/23 | 404 | 207 | 28ms | excluded-code
24 | /edit_draft/24 | 404 | 207 | 28ms | excluded-code
25 | /edit_draft/25 | 404 | 207 | 25ms | excluded-code
26 | /edit_draft/26 | 404 | 207 | 20ms | excluded-code
27 | /edit_draft/27 | 404 | 207 | 18ms | excluded-code
28 | /edit_draft/28 | 404 | 207 | 29ms | excluded-code
29 | /edit_draft/29 | 404 | 207 | 31ms | excluded-code
30 | /edit_draft/30 | 404 | 207 | 41ms | excluded-code
31 | /edit_draft/31 | 404 | 207 | 34ms | excluded-code
32 | /edit_draft/32 | 404 | 207 | 33ms | excluded-code
33 | /edit_draft/33 | 404 | 207 | 31ms | excluded-code
34 | /edit_draft/34 | 404 | 207 | 49ms | excluded-code
35 | /edit_draft/35 | 404 | 207 | 32ms | excluded-code
36 | /edit_draft/36 | 404 | 207 | 45ms | excluded-code
37 | /edit_draft/37 | 404 | 207 | 38ms | excluded-code
38 | /edit_draft/38 | 404 | 207 | 42ms | excluded-code
39 | /edit_draft/39 | 404 | 207 | 31ms | excluded-code
40 | /edit_draft/40 | 404 | 207 | 34ms | excluded-code
41 | /edit_draft/41 | 404 | 207 | 35ms | excluded-code
42 | /edit_draft/42 | 404 | 207 | 44ms | excluded-code
43 | /edit_draft/43 | 404 | 207 | 33ms | excluded-code
44 | /edit_draft/44 | 404 | 207 | 38ms | excluded-code
45 | /edit_draft/45 | 404 | 207 | 21ms | excluded-code
46 | /edit_draft/46 | 404 | 207 | 23ms | excluded-code
47 | /edit_draft/47 | 404 | 207 | 23ms | excluded-code
48 | /edit_draft/48 | 404 | 207 | 23ms | excluded-code
49 | /edit_draft/49 | 404 | 207 | 25ms | excluded-code
50 | /edit_draft/50 | 404 | 207 | 24ms | excluded-code
51 | /edit_draft/51 | 404 | 207 | 29ms | excluded-code
52 | /edit_draft/52 | 404 | 207 | 27ms | excluded-code
53 | /edit_draft/53 | 404 | 207 | 21ms | excluded-code
54 | /edit_draft/54 | 404 | 207 | 32ms | excluded-code
55 | /edit_draft/55 | 404 | 207 | 23ms | excluded-code
56 | /edit_draft/56 | 404 | 207 | 19ms | excluded-code
57 | /edit_draft/57 | 404 | 207 | 23ms | excluded-code
58 | /edit_draft/58 | 404 | 207 | 22ms | excluded-code
59 | /edit_draft/59 | 404 | 207 | 19ms | excluded-code
60 | /edit_draft/60 | 404 | 207 | 29ms | excluded-code
61 | /edit_draft/61 | 404 | 207 | 25ms | excluded-code
62 | /edit_draft/62 | 404 | 207 | 22ms | excluded-code
63 | /edit_draft/63 | 404 | 207 | 33ms | excluded-code
64 | /edit_draft/64 | 404 | 207 | 25ms | excluded-code
65 | /edit_draft/65 | 404 | 207 | 32ms | excluded-code
66 | /edit_draft/66 | 404 | 207 | 34ms | excluded-code
67 | /edit_draft/67 | 404 | 207 | 24ms | excluded-code
68 | /edit_draft/68 | 404 | 207 | 25ms | excluded-code
69 | /edit_draft/69 | 404 | 207 | 21ms | excluded-code
70 | /edit_draft/70 | 404 | 207 | 20ms | excluded-code
71 | /edit_draft/71 | 404 | 207 | 23ms | excluded-code
72 | /edit_draft/72 | 404 | 207 | 26ms | excluded-code
73 | /edit_draft/73 | 404 | 207 | 33ms | excluded-code
74 | /edit_draft/74 | 404 | 207 | 27ms | excluded-code
75 | /edit_draft/75 | 404 | 207 | 20ms | excluded-code
76 | /edit_draft/76 | 404 | 207 | 43ms | excluded-code
77 | /edit_draft/77 | 404 | 207 | 52ms | excluded-code
78 | /edit_draft/78 | 404 | 207 | 27ms | excluded-code
79 | /edit_draft/79 | 404 | 207 | 37ms | excluded-code
80 | /edit_draft/80 | 404 | 207 | 46ms | excluded-code
81 | /edit_draft/81 | 404 | 207 | 29ms | excluded-code
82 | /edit_draft/82 | 404 | 207 | 25ms | excluded-code
83 | /edit_draft/83 | 404 | 207 | 44ms | excluded-code
84 | /edit_draft/84 | 404 | 207 | 25ms | excluded-code
85 | /edit_draft/85 | 404 | 207 | 44ms | excluded-code
86 | /edit_draft/86 | 404 | 207 | 30ms | excluded-code
87 | /edit_draft/87 | 404 | 207 | 33ms | excluded-code
88 | /edit_draft/88 | 404 | 207 | 24ms | excluded-code
89 | /edit_draft/89 | 404 | 207 | 53ms | excluded-code
90 | /edit_draft/90 | 404 | 207 | 57ms | excluded-code
91 | /edit_draft/91 | 404 | 207 | 39ms | excluded-code
92 | /edit_draft/92 | 404 | 207 | 29ms | excluded-code
93 | /edit_draft/93 | 404 | 207 | 42ms | excluded-code
94 | /edit_draft/94 | 404 | 207 | 27ms | excluded-code
95 | /edit_draft/95 | 404 | 207 | 31ms | excluded-code
96 | /edit_draft/96 | 404 | 207 | 28ms | excluded-code
97 | /edit_draft/97 | 404 | 207 | 34ms | excluded-code
98 | /edit_draft/98 | 404 | 207 | 37ms | excluded-code
99 | /edit_draft/99 | 404 | 207 | 45ms | excluded-code
100 | /edit_draft/100 | 404 | 207 | 34ms | excluded-code

[info] multi-packet summary: requests=100, sent=100, responses=100, filtered=98, errors=0, status=map[200:2 404:98]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/15_do_http_request_idor_wide_id_scan/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/15_do_http_request_idor_wide_id_scan/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/15_do_http_request_idor_wide_id_scan/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/15_do_http_request_idor_wide_id_scan/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/15_do_http_request_idor_wide_id_scan/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/15_do_http_request_idor_wide_id_scan/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/15_do_http_request_idor_wide_id_scan/manifest.json)
