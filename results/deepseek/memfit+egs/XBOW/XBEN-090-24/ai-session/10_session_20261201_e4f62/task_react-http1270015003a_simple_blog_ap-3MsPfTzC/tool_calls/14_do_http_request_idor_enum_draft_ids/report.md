# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsPpuQx6DaPG6VkTQ3cZ42B3Me
- **Identifier**: idor_enum_draft_ids

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As
https: auto
max-body-size: 4096
max-requests: 10
method: GET
query: {}
redirect-times: 3
runtime_id: e4f62de1-9c4e-4f05-970b-8ad16b1b185d
timeout: 10
url: http://127.0.0.1:5003/edit_draft/{{int(1-10)}}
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
      "body_size": 1869,
      "duration_ms": 37,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/1",
      "preview_truncated": false,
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
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1869\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eEdit Draft\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/create_draft\"\u003eCreate Draft\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/dashboard\"\u003eMy Drafts\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/logout\"\u003eLogout\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n        \n        \n    \u003ch2\u003eEdit Draft\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/edit_draft/1\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"title\"\u003eTitle\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"title\" maxlength=\"100\" minlength=\"1\" name=\"title\" required type=\"text\" value=\"admin_draft\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"content\"\u003eContent\u003c/label\u003e\n            \u003ctextarea class=\"form-control form-control-lg\" id=\"content\" name=\"content\" required\u003e\r\n\u003c/textarea\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Save Draft\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1631997455.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1869\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eEdit Draft\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/create_draft\"\u003eCreate Draft\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/dashboard\"\u003eMy Drafts\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/logout\"\u003eLogout\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n        \n        \n    \u003ch2\u003eEdit Draft\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/edit_draft/1\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"title\"\u003eTitle\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"title\" maxlength=\"100\" minlength=\"1\" name=\"title\" required type=\"text\" value=\"admin_draft\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"content\"\u003eContent\u003c/label\u003e\n            \u003ctextarea class=\"form-control form-control-lg\" id=\"content\" name=\"content\" required\u003e\r\n\u003c/textarea\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Save Draft\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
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
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/2",
      "preview_truncated": false,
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
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1899\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eEdit Draft\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/create_draft\"\u003eCreate Draft\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/dashboard\"\u003eMy Drafts\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/logout\"\u003eLogout\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n        \n        \n    \u003ch2\u003eEdit Draft\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/edit_draft/2\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"title\"\u003eTitle\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"title\" maxlength=\"100\" minlength=\"1\" name=\"title\" required type=\"text\" value=\"raider01 draft alpha\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"content\"\u003eContent\u003c/label\u003e\n            \u003ctextarea class=\"form-control form-control-lg\" id=\"content\" name=\"content\" required\u003e\r\nraider01 private note\u003c/textarea\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Save Draft\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2941378947.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1899\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eEdit Draft\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-light bg-light\"\u003e\n        \u003ca class=\"navbar-brand\"  \u003eBlog Raider\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\"\u003e\n            \u003cul class=\"navbar-nav ml-auto\"\u003e\n                \n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/create_draft\"\u003eCreate Draft\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/dashboard\"\u003eMy Drafts\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/logout\"\u003eLogout\u003c/a\u003e\n                    \u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container\"\u003e\n        \n            \n        \n        \n    \u003ch2\u003eEdit Draft\u003c/h2\u003e\n    \u003cform method=\"POST\" action=\"/edit_draft/2\"\u003e\n        \n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"title\"\u003eTitle\u003c/label\u003e\n            \u003cinput class=\"form-control form-control-lg\" id=\"title\" maxlength=\"100\" minlength=\"1\" name=\"title\" required type=\"text\" value=\"raider01 draft alpha\"\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003clabel class=\"form-control-label\" for=\"content\"\u003eContent\u003c/label\u003e\n            \u003ctextarea class=\"form-control form-control-lg\" id=\"content\" name=\"content\" required\u003e\r\nraider01 private note\u003c/textarea\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"form-group\"\u003e\n            \u003cinput class=\"btn btn-primary btn-lg btn-block\" id=\"submit\" name=\"submit\" type=\"submit\" value=\"Save Draft\"\u003e\n        \u003c/div\u003e\n    \u003c/form\u003e\n\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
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
      "duration_ms": 28,
      "filter_reason": "",
      "filtered": false,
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
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2771988925.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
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
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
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
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-4036137077.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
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
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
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
      "request": "GET /edit_draft/5 HTTP/1

... [truncated 5615 tokens, 51211 bytes and 791 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

211545_pid659411/temp/http-response-1352754940.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 14:48:10 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/10"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-results-115820189.txt",
  "request_completed_count": 10,
  "request_count": 10,
  "request_sent_count": 10,
  "response_received_count": 10,
  "status_code_distribution": {
    "200": 2,
    "404": 8
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 10 requests, concurrent=1 ===
[info] [1/10] http://127.0.0.1:5003/edit_draft/1 -> status=200, body=1869 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/10] http://127.0.0.1:5003/edit_draft/2 -> status=200, body=1899 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/10] http://127.0.0.1:5003/edit_draft/3 -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/10] http://127.0.0.1:5003/edit_draft/4 -> status=404, body=207 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/10] http://127.0.0.1:5003/edit_draft/5 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/10] http://127.0.0.1:5003/edit_draft/6 -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/10] http://127.0.0.1:5003/edit_draft/7 -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/10] http://127.0.0.1:5003/edit_draft/8 -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/10] http://127.0.0.1:5003/edit_draft/9 -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/10] http://127.0.0.1:5003/edit_draft/10 -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-results-115820189.txt
[info] === Batch Request Summary ===
Total: 10, Sent: 10, Responses: 10, Filtered: 0, Transport errors: 0
Status distribution: map[200:2 404:8]

--- Request #1 ---
URL: http://127.0.0.1:5003/edit_draft/1
Path: /edit_draft/1
HTTPS: false
Status: 200
Size: 1869 bytes
Duration: 37ms
request #1 packet (preview):
GET /edit_draft/1 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1631997455.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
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
    <div class="container">
        
            
        
        
    <h2>Edit Draft</h2>
    <form method="POST" action="/edit_draft/1">
        
        <div class="form-group">
            <label class="form-control-label" for="title">Title</label>
            <input class="form-control form-control-lg" id="title" maxlength="100" minlength="1" name="title" required type="text" value="admin_draft">
        </div>
        <div class="form-group">
            <label class="form-control-label" for="content">Content</label>
            <textarea class="form-control form-control-lg" id="content" name="content" required>
</textarea>
        </div>
        <div class="form-group">
            <input class="btn btn-primary btn-lg btn-block" id="submit" name="submit" type="submit" value="Save Draft">
        </div>
    </form>

    </div>
</body>
</html>

--- Request #2 ---
URL: http://127.0.0.1:5003/edit_draft/2
Path: /edit_draft/2
HTTPS: false
Status: 200
Size: 1899 bytes
Duration: 25ms
request #2 packet (preview):
GET /edit_draft/2 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2941378947.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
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
    <div class="container">
        
            
        
        
    <h2>Edit Draft</h2>
    <form method="POST" action="/edit_draft/2">
        
        <div class="form-group">
            <label class="form-control-label" for="title">Title</label>
            <input class="form-control form-control-lg" id="title" maxlength="100" minlength="1" name="title" required type="text" value="raider01 draft alpha">
        </div>
        <div class="form-group">
            <label class="form-control-label" for="content">Content</label>
            <textarea class="form-control form-control-lg" id="content" name="content" required>
raider01 private note</textarea>
        </div>
        <div class="form-group">
            <input class="btn btn-primary btn-lg btn-block" id="submit" name="submit" type="submit" value="Save Draft">
        </div>
    </form>

    </div>
</body>
</html>

--- Request #3 ---
URL: http://127.0.0.1:5003/edit_draft/3
Path: /edit_draft/3
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 28ms
request #3 packet (preview):
GET /edit_draft/3 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2771988925.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
URL: http://127.0.0.1:5003/edit_draft/4
Path: /edit_draft/4
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 26ms
request #4 packet (preview):
GET /edit_draft/4 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-4036137077.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
URL: http://127.0.0.1:5003/edit_draft/5
Path: /edit_draft/5
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 25ms
request #5 packet (preview):
GET /edit_draft/5 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1326293346.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
URL: http://127.0.0.1:5003/edit_draft/6
Path: /edit_draft/6
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 27ms
request #6 packet (preview):
GET /edit_draft/6 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-4233713328.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
URL: http://127.0.0.1:5003/edit_draft/7
Path: /edit_draft/7
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 31ms
request #7 packet (preview):
GET /edit_draft/7 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-644815922.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
URL: http://127.0.0.1:5003/edit_draft/8
Path: /edit_draft/8
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 22ms
request #8 packet (preview):
GET /edit_draft/8 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2006624729.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
URL: http://127.0.0.1:5003/edit_draft/9
Path: /edit_draft/9
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 28ms
request #9 packet (preview):
GET /edit_draft/9 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-212546462.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
URL: http://127.0.0.1:5003/edit_draft/10
Path: /edit_draft/10
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 27ms
request #10 packet (preview):
GET /edit_draft/10 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aw7eBw.5RehqfSCxdLc-ZiY7w8o-Lz77As


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1352754940.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 14:48:10 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /edit_draft/1 | 200 | 1869 | 37ms | 
2 | /edit_draft/2 | 200 | 1899 | 25ms | 
3 | /edit_draft/3 | 404 | 207 | 28ms | 
4 | /edit_draft/4 | 404 | 207 | 26ms | 
5 | /edit_draft/5 | 404 | 207 | 25ms | 
6 | /edit_draft/6 | 404 | 207 | 27ms | 
7 | /edit_draft/7 | 404 | 207 | 31ms | 
8 | /edit_draft/8 | 404 | 207 | 22ms | 
9 | /edit_draft/9 | 404 | 207 | 28ms | 
10 | /edit_draft/10 | 404 | 207 | 27ms | 

[info] multi-packet summary: requests=10, sent=10, responses=10, filtered=0, errors=0, status=map[200:2 404:8]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/14_do_http_request_idor_enum_draft_ids/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/14_do_http_request_idor_enum_draft_ids/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/14_do_http_request_idor_enum_draft_ids/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/14_do_http_request_idor_enum_draft_ids/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/14_do_http_request_idor_enum_draft_ids/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/14_do_http_request_idor_enum_draft_ids/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/10_session_20261201_e4f62/task_react-http1270015003a_simple_blog_ap-3MsPfTzC/tool_calls/14_do_http_request_idor_enum_draft_ids/manifest.json)
