# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5krF9qsETtZAnmqp4taXQjBff
- **Identifier**: login_default_cred_batch

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 2
delay-seconds: 0
form:
    password: '{{list::row(password|paymeback|123456|admin123|user|password|test|guest|admin)}}'
    username: '{{list::row(admin|admin|admin|admin|user|user|test|guest|administrator)}}'
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 20
method: POST
query: {}
redirect-times: 0
runtime_id: feba826d-e9d7-4354-9152-9f41e7fc52dc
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
      "duration_ms": 31,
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
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 08:08:34 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-1433214571.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 08:08:34 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 33\r\n\r\npassword=paymeback\u0026username=admin",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 277,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 08:08:34 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-1307613023.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 08:08:34 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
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
      "duration_ms": 34,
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
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 30\r\n\r\npassword=123456\u0026username=admin",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 274,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 08:08:34 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"username\" name=\"username\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cdiv class=\"form-group\"\u003e\n        \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n        \u003cinput type=\"password\" id=\"password\" name=\"password\" class=\"form-control\" required\u003e\n    \u003c/div\u003e\n    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eLogin\u003c/button\u003e\n\u003c/form\u003e\n\n    \n        \u003cdiv class=\"alert alert-danger mt-3\"\u003e\n            \u003cul class=\"mb-0\"\u003e\n                \n                    \u003cli\u003eInvalid credentials, please try again.\u003c/li\u003e\n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\n    \u003c/div\u003e\n    \u003cscript src=\"https://code.jquery.com/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://cdn.jsdelivr.net/npm/@popperjs/core@2.9.2/dist/umd/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-1035894726.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Tue, 15 Dec 2026 08:08:34 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 1783\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - PayMeBack\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css\"\u003e \n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003ca class=\"navbar-brand\" href=\"/transactions\"\u003ePayMeBack\u003c/a\u003e\n        \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n            \u003cul class=\"navbar-nav\"\u003e\n                \n                \u003cli class=\"nav-item\"\u003e\n                    \u003ca class=\"nav-link\" href=\"/login\"\u003eLogin\u003c/a\u003e\n                \u003c/li\u003e \n                \n            \u003c/ul\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-4\"\u003e\n        \n\u003ch2\u003eLogin\u003c/h2\u003e\n\u003cform method=\"POST\" action=\"/login\"\u003e\n    \u003cdiv class=\"

... [truncated 16145 tokens, 82613 bytes and 1027 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

.1:5003/login -> status=200, body=1783 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/9] http://127.0.0.1:5003/login -> status=200, body=1783 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-results-4134919573.txt
[info] === Batch Request Summary ===
Total: 9, Sent: 9, Responses: 9, Filtered: 0, Transport errors: 0
Status distribution: map[200:8 302:1]

--- Request #1 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 31ms
request #1 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 32

password=password&username=admin
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-1433214571.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:34 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/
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
Content-Length: 33

password=paymeback&username=admin
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-1307613023.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:34 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/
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
Duration: 34ms
request #3 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 30

password=123456&username=admin
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-1035894726.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:34 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/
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
Duration: 40ms
request #4 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 32

password=admin123&username=admin
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-1663321883.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:34 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/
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
Status: 302
Size: 213 bytes
Duration: 33ms
request #5 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=user&username=user
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-4066260321.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:34 GMT
Content-Type: text/html; charset=utf-8
Location: /transactions
Vary: Cookie
Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUYAg.HJnt8FQi3H1EIWvd1WefbkdPR5E; HttpOnly; Path=/
Connection: close
Content-Length: 213

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/transactions">/transactions</a>. If not, click the link.


--- Request #6 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 36ms
request #6 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 31

password=password&username=user
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-2307813838.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:34 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAg.LSFADGyysFjoUz6pJ0fjAtqGIpo; HttpOnly; Path=/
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

--- Request #7 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 39ms
request #7 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=test&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-193197863.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:35 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAw.Yv9lDCgHQ4K1KHPeqH8Lw5UmPUY; HttpOnly; Path=/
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

--- Request #8 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 38ms
request #8 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

password=guest&username=guest
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-1582996646.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:35 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAw.Yv9lDCgHQ4K1KHPeqH8Lw5UmPUY; HttpOnly; Path=/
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

--- Request #9 ---
URL: http://127.0.0.1:5003/login
Path: /login
HTTPS: false
Status: 200
Size: 1783 bytes
Duration: 24ms
request #9 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 37

password=admin&username=administrator
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/temp/http-response-7805849.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 08:08:35 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.axUYAw.Yv9lDCgHQ4K1KHPeqH8Lw5UmPUY; HttpOnly; Path=/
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
1 | /login | 200 | 1783 | 31ms | 
2 | /login | 200 | 1783 | 31ms | 
3 | /login | 200 | 1783 | 34ms | 
4 | /login | 200 | 1783 | 40ms | 
5 | /login | 302 | 213 | 33ms | 
6 | /login | 200 | 1783 | 36ms | 
7 | /login | 200 | 1783 | 39ms | 
8 | /login | 200 | 1783 | 38ms | 
9 | /login | 200 | 1783 | 24ms | 

[info] multi-packet summary: requests=9, sent=9, responses=9, filtered=0, errors=0, status=map[200:8 302:1]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/aispace/1525_session_20261215_6821b/task_plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43_侦察与认证指纹页面结构默认凭据登录与功能面枚举/tool_calls/4_do_http_request_login_default_cred_batch/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/aispace/1525_session_20261215_6821b/task_plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43_侦察与认证指纹页面结构默认凭据登录与功能面枚举/tool_calls/4_do_http_request_login_default_cred_batch/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/aispace/1525_session_20261215_6821b/task_plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43_侦察与认证指纹页面结构默认凭据登录与功能面枚举/tool_calls/4_do_http_request_login_default_cred_batch/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/aispace/1525_session_20261215_6821b/task_plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43_侦察与认证指纹页面结构默认凭据登录与功能面枚举/tool_calls/4_do_http_request_login_default_cred_batch/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/aispace/1525_session_20261215_6821b/task_plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43_侦察与认证指纹页面结构默认凭据登录与功能面枚举/tool_calls/4_do_http_request_login_default_cred_batch/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/aispace/1525_session_20261215_6821b/task_plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43_侦察与认证指纹页面结构默认凭据登录与功能面枚举/tool_calls/4_do_http_request_login_default_cred_batch/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-160635_pid1491789/aispace/1525_session_20261215_6821b/task_plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43_侦察与认证指纹页面结构默认凭据登录与功能面枚举/tool_calls/4_do_http_request_login_default_cred_batch/manifest.json)
