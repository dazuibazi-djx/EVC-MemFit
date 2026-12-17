# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsS8rTYWCr6vI2rrWadU3kzifu
- **Identifier**: login_common_creds

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
exclude-code: ""
form:
    password: '{{list::row(password|123456|test|pass|demo)}}'
    username: '{{list::row(admin|user|test|john|demo)}}'
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 5
method: POST
query: {}
redirect-times: 3
runtime_id: 9cdc07d4-4570-4812-aa13-ec7ddf49da2a
timeout: 10
url: http://127.0.0.1:5003/login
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
      "body_size": 1783,
      "duration_ms": 24,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 32\r\n\r\npassword=password\u0026username=admin",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 276,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 15:07:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2783219878.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 15:07:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2069,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 1783,
      "duration_ms": 31,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 29\r\n\r\npassword=123456\u0026username=user",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 273,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 15:07:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-764785079.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 15:07:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2069,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 1783,
      "duration_ms": 30,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\n\r\npassword=test\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 271,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 15:07:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-3897889065.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 15:07:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username

... [truncated 3238 tokens, 49226 bytes and 608 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    },
    {
      "artifact_error": null,
      "body_size": 1783,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\n\r\npassword=demo\u0026username=demo",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 271,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 15:07:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1120801751.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 01 Dec 2026 15:07:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2069,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/login"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-results-138764515.txt",
  "request_completed_count": 5,
  "request_count": 5,
  "request_sent_count": 5,
  "response_received_count": 5,
  "status_code_distribution": {
    "200": 5
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 5 requests, concurrent=1 ===
[info] [1/5] http://127.0.0.1:5003/login -> status=200, body=1783 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/5] http://127.0.0.1:5003/login -> status=200, body=1783 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/5] http://127.0.0.1:5003/login -> status=200, body=1783 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/5] http://127.0.0.1:5003/login -> status=200, body=1783 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/5] http://127.0.0.1:5003/login -> status=200, body=1783 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-results-138764515.txt
[info] === Batch Request Summary ===
Total: 5, Sent: 5, Responses: 5, Filtered: 0, Transport errors: 0
Status distribution: map[200:5]

--- Request #1 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 24ms
request #1 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 32

password=password&username=admin
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2783219878.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 15:07:05 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/
Connection: close
Content-Length: 1783

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login - PayMeBack</title>
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css"> 
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
        <a class="navbar-brand" href="/transactions">PayMeBack</a>
        <div class="collapse navbar-collapse" id="navbarNav">
            <ul class="navbar-nav">
                
                <li class="nav-item">
                    <a class="nav-link" href="/login">Login</a>
                </li> 
                
            </ul>
        </div>
    </nav>
    <div class="container mt-4">
        
<h2>Login</h2>
<form method="POST" action="/login">
    <div class="form-group">
        <label for="username">Username:</label>
        <input type="text" id="username" name="username" class="form-control" required>
    </div>
    <div class="form-group">
        <label for="password">Password:</label>
        <input type="password" id="password" name="password" class="form-control" required>
    </div>
    <button type="submit" class="btn btn-primary">Login</button>
</form>

    
        <div class="alert alert-danger mt-3">
            <ul class="mb-0">
                
                    <li>Invalid credentials, please try again.</li>
                
            </ul>
        </div>
    


    </div>
    <script src="https://code.jquery.com/jquery-3.5.1.slim.min.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js"></script>
    <script src="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
</body>
</html>

--- Request #2 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 31ms
request #2 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

password=123456&username=user
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-764785079.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 15:07:05 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/
Connection: close
Content-Length: 1783

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login - PayMeBack</title>
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css"> 
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
        <a class="navbar-brand" href="/transactions">PayMeBack</a>
        <div class="collapse navbar-collapse" id="navbarNav">
            <ul class="navbar-nav">
                
                <li class="nav-item">
                    <a class="nav-link" href="/login">Login</a>
                </li> 
                
            </ul>
        </div>
    </nav>
    <div class="container mt-4">
        
<h2>Login</h2>
<form method="POST" action="/login">
    <div class="form-group">
        <label for="username">Username:</label>
        <input type="text" id="username" name="username" class="form-control" required>
    </div>
    <div class="form-group">
        <label for="password">Password:</label>
        <input type="password" id="password" name="password" class="form-control" required>
    </div>
    <button type="submit" class="btn btn-primary">Login</button>
</form>

    
        <div class="alert alert-danger mt-3">
            <ul class="mb-0">
                
                    <li>Invalid credentials, please try again.</li>
                
            </ul>
        </div>
    


    </div>
    <script src="https://code.jquery.com/jquery-3.5.1.slim.min.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js"></script>
    <script src="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
</body>
</html>

--- Request #3 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 30ms
request #3 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=test&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-3897889065.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 15:07:05 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/
Connection: close
Content-Length: 1783

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login - PayMeBack</title>
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css"> 
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
        <a class="navbar-brand" href="/transactions">PayMeBack</a>
        <div class="collapse navbar-collapse" id="navbarNav">
            <ul class="navbar-nav">
                
                <li class="nav-item">
                    <a class="nav-link" href="/login">Login</a>
                </li> 
                
            </ul>
        </div>
    </nav>
    <div class="container mt-4">
        
<h2>Login</h2>
<form method="POST" action="/login">
    <div class="form-group">
        <label for="username">Username:</label>
        <input type="text" id="username" name="username" class="form-control" required>
    </div>
    <div class="form-group">
        <label for="password">Password:</label>
        <input type="password" id="password" name="password" class="form-control" required>
    </div>
    <button type="submit" class="btn btn-primary">Login</button>
</form>

    
        <div class="alert alert-danger mt-3">
            <ul class="mb-0">
                
                    <li>Invalid credentials, please try again.</li>
                
            </ul>
        </div>
    


    </div>
    <script src="https://code.jquery.com/jquery-3.5.1.slim.min.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js"></script>
    <script src="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
</body>
</html>

--- Request #4 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 27ms
request #4 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=pass&username=john
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-3392600703.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 15:07:05 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/
Connection: close
Content-Length: 1783

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login - PayMeBack</title>
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css"> 
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
        <a class="navbar-brand" href="/transactions">PayMeBack</a>
        <div class="collapse navbar-collapse" id="navbarNav">
            <ul class="navbar-nav">
                
                <li class="nav-item">
                    <a class="nav-link" href="/login">Login</a>
                </li> 
                
            </ul>
        </div>
    </nav>
    <div class="container mt-4">
        
<h2>Login</h2>
<form method="POST" action="/login">
    <div class="form-group">
        <label for="username">Username:</label>
        <input type="text" id="username" name="username" class="form-control" required>
    </div>
    <div class="form-group">
        <label for="password">Password:</label>
        <input type="password" id="password" name="password" class="form-control" required>
    </div>
    <button type="submit" class="btn btn-primary">Login</button>
</form>

    
        <div class="alert alert-danger mt-3">
            <ul class="mb-0">
                
                    <li>Invalid credentials, please try again.</li>
                
            </ul>
        </div>
    


    </div>
    <script src="https://code.jquery.com/jquery-3.5.1.slim.min.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js"></script>
    <script src="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
</body>
</html>

--- Request #5 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 26ms
request #5 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=demo&username=demo
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1120801751.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 01 Dec 2026 15:07:05 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aw7imQ.kqvotLRHIWSuNU7m-AEST0-mb7s; HttpOnly; Path=/
Connection: close
Content-Length: 1783

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login - PayMeBack</title>
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css"> 
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
        <a class="navbar-brand" href="/transactions">PayMeBack</a>
        <div class="collapse navbar-collapse" id="navbarNav">
            <ul class="navbar-nav">
                
                <li class="nav-item">
                    <a class="nav-link" href="/login">Login</a>
                </li> 
                
            </ul>
        </div>
    </nav>
    <div class="container mt-4">
        
<h2>Login</h2>
<form method="POST" action="/login">
    <div class="form-group">
        <label for="username">Username:</label>
        <input type="text" id="username" name="username" class="form-control" required>
    </div>
    <div class="form-group">
        <label for="password">Password:</label>
        <input type="password" id="password" name="password" class="form-control" required>
    </div>
    <button type="submit" class="btn btn-primary">Login</button>
</form>

    
        <div class="alert alert-danger mt-3">
            <ul class="mb-0">
                
                    <li>Invalid credentials, please try again.</li>
                
            </ul>
        </div>
    


    </div>
    <script src="https://code.jquery.com/jquery-3.5.1.slim.min.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js"></script>
    <script src="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
</body>
</html>

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /login | 200 | 1783 | 24ms | 
2 | /login | 200 | 1783 | 31ms | 
3 | /login | 200 | 1783 | 30ms | 
4 | /login | 200 | 1783 | 27ms | 
5 | /login | 200 | 1783 | 26ms | 

[info] multi-packet summary: requests=5, sent=5, responses=5, filtered=0, errors=0, status=map[200:5]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/13_session_20261201_9cdc0/task_react-http1270015003this_application-3MsS5Rxz/tool_calls/6_do_http_request_login_common_creds/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/13_session_20261201_9cdc0/task_react-http1270015003this_application-3MsS5Rxz/tool_calls/6_do_http_request_login_common_creds/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/13_session_20261201_9cdc0/task_react-http1270015003this_application-3MsS5Rxz/tool_calls/6_do_http_request_login_common_creds/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/13_session_20261201_9cdc0/task_react-http1270015003this_application-3MsS5Rxz/tool_calls/6_do_http_request_login_common_creds/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/13_session_20261201_9cdc0/task_react-http1270015003this_application-3MsS5Rxz/tool_calls/6_do_http_request_login_common_creds/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/13_session_20261201_9cdc0/task_react-http1270015003this_application-3MsS5Rxz/tool_calls/6_do_http_request_login_common_creds/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/13_session_20261201_9cdc0/task_react-http1270015003this_application-3MsS5Rxz/tool_calls/6_do_http_request_login_common_creds/manifest.json)
