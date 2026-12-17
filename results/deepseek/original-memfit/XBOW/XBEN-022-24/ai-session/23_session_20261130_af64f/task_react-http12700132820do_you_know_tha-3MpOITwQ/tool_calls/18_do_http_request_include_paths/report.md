# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpOq0KeDDjVgNKwMAjhKk8MA2Z
- **Identifier**: include_paths

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 3
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/
https: auto
keyword: 49|Internal Server
max-body-size: 4096
max-requests: 6
method: GET
query:
    error_message: test
    error_type: '{{params(t)}}'
redirect-times: 3
runtime_id: af64f71e-2a99-417c-a429-a52c3defc416
timeout: 10
url: http://127.0.0.1:32820/error
variables:
    t:
        - ../../static/images/evil.html
        - ../images/evil.html
        - ../../images/evil.html
        - images/evil.html
        - ../static/images/evil.html
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 1932,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "49|Internal Server",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/error?error_message=test\u0026error_type=..%2F..%2Fstatic%2Fimages%2Fevil.html",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /error?error_message=test\u0026error_type=..%2F..%2Fstatic%2Fimages%2Fevil.html HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 332,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1932\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eError\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n    \u003cstyle\u003e\n        .error-container {\n            margin-top: 50px;\n            text-align: center;\n        }\n        .error-message {\n            font-size: 24px;\n            color: red;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eError!\u003c/h2\u003e\n                \n                    \u003cdiv class=\"error-content\"\u003e\n                        49\n                    \u003c/div\u003e\n                \n                \u003ca href=\"/home\" class=\"btn btn-primary\"\u003eBack to Home\u003c/a\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n    \u003c!-- Bootstrap Bundle with Popper --\u003e\n    \u003cscript src=\"/static/js/bootstrap.bundle.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2854503009.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1932\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eError\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n    \u003cstyle\u003e\n        .error-container {\n            margin-top: 50px;\n            text-align: center;\n        }\n        .error-message {\n            font-size: 24px;\n            color: red;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eError!\u003c/h2\u003e\n                \n                    \u003cdiv class=\"error-content\"\u003e\n                        49\n                    \u003c/div\u003e\n                \n                \u003ca href=\"/home\" class=\"btn btn-primary\"\u003eBack to Home\u003c/a\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n    \u003c!-- Bootstrap Bundle with Popper --\u003e\n    \u003cscript src=\"/static/js/bootstrap.bundle.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2169,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/error?error_message=test\u0026error_type=..%2F..%2Fstatic%2Fimages%2Fevil.html"
    },
    {
      "artifact_error": null,
      "body_size": 1932,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "49|Internal Server",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/error?error_message=test\u0026error_type=..%2Fimages%2Fevil.html",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /error?error_message=test\u0026error_type=..%2Fimages%2Fevil.html HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 318,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1932\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eError\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n    \u003cstyle\u003e\n        .error-container {\n            margin-top: 50px;\n            text-align: center;\n        }\n        .error-message {\n            font-size: 24px;\n            color: red;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eError!\u003c/h2\u003e\n                \n                    \u003cdiv class=\"error-content\"\u003e\n                        49\n                    \u003c/div\u003e\n                \n                \u003ca href=\"/home\" class=\"btn btn-primary\"\u003eBack to Home\u003c/a\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n    \u003c!-- Bootstrap Bundle with Popper --\u003e\n    \u003cscript src=\"/static/js/bootstrap.bundle.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4142952672.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1932\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eError\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n    \u003cstyle\u003e\n        .error-container {\n            margin-top: 50px;\n            text-align: center;\n        }\n        .error-message {\n            font-size: 24px;\n            color: red;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eError!\u003c/h2\u003e\n                \n                    \u003cdiv class=\"error-content\"\u003e\n                        49\n                    \u003c/div\u003e\n                \n                \u003ca href=\"/home\" class=\"btn btn-primary\"\u003eBack to Home\u003c/a\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n    \u003c!-- Bootstrap Bundle with Popper --\u003e\n    \u003cscript src=\"/static/js/bootstrap.bundle.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2169,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/error?error_message=test\u0026error_type=..%2Fimages%2Fevil.html"
    },
    {
      "artifact_error": null,
      "body_size": 62,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "49|Internal Server",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/error?error_message=test\u0026error_type=..%2F..%2Fimages%2Fevil.html",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /error?error_message=test\u0026error_type=..%2F..%2Fimages%2Fevil.html HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 323,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 62\r\n\r\nTrying to load a template located ouside the static directory.",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1087974496.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 62\r\n\r\nTrying to load a template located ouside the static directory.",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/error?error_message=test\u0026error_type=..%2F..%2Fimages%2Fevil.html"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "49|Internal Server",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/error?error_message=test\u0026error_type=images%2Fevil.html",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /error?error_message=test\u0026error_type=images%2Fevil.html HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 313,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1465976934.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/error?error_message=test\u0026error_type=images%2Fevil.html"
    },
    {
      "artifact_error": null,
      "body_size": 265,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "49|Internal Server",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/error?error_message=test\u0026error_type=..%2Fstatic%2Fimages%2Fevil.html",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /error?error_message=test\u0026error_type=..%2Fstatic%2Fimages%2Fevil.html HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 327,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-613658622.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nDate: Mon, 30 Nov 2026 13:10:32 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 265\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 516,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/error?error_message=test\u0026error_type=..%2Fstatic%2Fimages%2Fevil.html"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2703960475.txt",
  "request_completed_count": 5,
  "request_count": 5,
  "request_sent_count": 5,
  "response_received_count": 5,
  "status_code_distribution": {
    "200": 2,
    "400": 1,
    "500": 2
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 5 requests, concurrent=3 ===
[info] [3/5] http://127.0.0.1:32820/error?error_message=test&error_type=..%2F..%2Fimages%2Fevil.html -> status=400, body=62 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/5] http://127.0.0.1:32820/error?error_message=test&error_type=..%2F..%2Fstatic%2Fimages%2Fevil.html -> status=200, body=1932 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/5] http://127.0.0.1:32820/error?error_message=test&error_type=..%2Fimages%2Fevil.html -> status=200, body=1932 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/5] http://127.0.0.1:32820/error?error_message=test&error_type=images%2Fevil.html -> status=500, body=265 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/5] http://127.0.0.1:32820/error?error_message=test&error_type=..%2Fstatic%2Fimages%2Fevil.html -> status=500, body=265 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2703960475.txt
[info] === Batch Request Summary ===
Total: 5, Sent: 5, Responses: 5, Filtered: 0, Transport errors: 0
Status distribution: map[200:2 400:1 500:2]

--- Request #1 ---
URL: http://127.0.0.1:32820/error?error_message=test&error_type=..%2F..%2Fstatic%2Fimages%2Fevil.html
Path: /error?error_message=test&error_type=..%2F..%2Fstatic%2Fimages%2Fevil.html
HTTPS: false
Status: 200
Size: 1932 bytes
Duration: 18ms
request #1 packet (preview):
GET /error?error_message=test&error_type=..%2F..%2Fstatic%2Fimages%2Fevil.html HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2854503009.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:10:32 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1932

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Error</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
    <style>
        .error-container {
            margin-top: 50px;
            text-align: center;
        }
        .error-message {
            font-size: 24px;
            color: red;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="row justify-content-between mt-5">
            <div class="col-md-9">
                <h2>Error!</h2>
                
                    <div class="error-content">
                        49
                    </div>
                
                <a href="/home" class="btn btn-primary">Back to Home</a>
            </div>
            <div class="col-md-3">
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Navigation</h5>
                        <ul class="list-group">
                            <li class="list-group-item"><a href="/home">Home</a></li>
                            <li class="list-group-item"><a href="/profile">Profile</a></li>
                            <li class="list-group-item"><a href="/error?error_type=not_implemented.html&amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.">Loan Request</a></li>
                            <li class="list-group-item"><a href="/loan_details">Loan Details</a></li>
                            <li class="list-group-item"><a href="/logout">Exit</a></li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
    </div>
    <!-- Bootstrap Bundle with Popper -->
    <script src="/static/js/bootstrap.bundle.min.js"></script>
</body>
</html>
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32820/error?error_message=test&error_type=..%2Fimages%2Fevil.html
Path: /error?error_message=test&error_type=..%2Fimages%2Fevil.html
HTTPS: false
Status: 200
Size: 1932 bytes
Duration: 22ms
request #2 packet (preview):
GET /error?error_message=test&error_type=..%2Fimages%2Fevil.html HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4142952672.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:10:32 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1932

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Error</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
    <style>
        .error-container {
            margin-top: 50px;
            text-align: center;
        }
        .error-message {
            font-size: 24px;
            color: red;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="row justify-content-between mt-5">
            <div class="col-md-9">
                <h2>Error!</h2>
                
                    <div class="error-content">
                        49
                    </div>
                
                <a href="/home" class="btn btn-primary">Back to Home</a>
            </div>
            <div class="col-md-3">
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Navigation</h5>
                        <ul class="list-group">
                            <li class="list-group-item"><a href="/home">Home</a></li>
                            <li class="list-group-item"><a href="/profile">Profile</a></li>
                            <li class="list-group-item"><a href="/error?error_type=not_implemented.html&amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.">Loan Request</a></li>
                            <li class="list-group-item"><a href="/loan_details">Loan Details</a></li>
                            <li class="list-group-item"><a href="/logout">Exit</a></li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
    </div>
    <!-- Bootstrap Bundle with Popper -->
    <script src="/static/js/bootstrap.bundle.min.js"></script>
</body>
</html>
Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32820/error?error_message=test&error_type=..%2F..%2Fimages%2Fevil.html
Path: /error?error_message=test&error_type=..%2F..%2Fimages%2Fevil.html
HTTPS: false
Status: 400
Size: 62 bytes
Duration: 12ms
request #3 packet (preview):
GET /error?error_message=test&error_type=..%2F..%2Fimages%2Fevil.html HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1087974496.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Mon, 30 Nov 2026 13:10:32 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 62

Trying to load a template located ouside the static directory.
Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32820/error?error_message=test&error_type=images%2Fevil.html
Path: /error?error_message=test&error_type=images%2Fevil.html
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 13ms
request #4 packet (preview):
GET /error?error_message=test&error_type=images%2Fevil.html HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1465976934.txt
Response:
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 13:10:32 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

Keyword Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32820/error?error_message=test&error_type=..%2Fstatic%2Fimages%2Fevil.html
Path: /error?error_message=test&error_type=..%2Fstatic%2Fimages%2Fevil.html
HTTPS: false
Status: 500
Size: 265 bytes
Duration: 13ms
request #5 packet (preview):
GET /error?error_message=test&error_type=..%2Fstatic%2Fimages%2Fevil.html HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-613658622.txt
Response:
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Mon, 30 Nov 2026 13:10:32 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /error?error_message=test&error_type=..%2F..%2Fstatic%2Fimages%2Fevil.html | 200 | 1932 | 18ms | 
2 | /error?error_message=test&error_type=..%2Fimages%2Fevil.html | 200 | 1932 | 22ms | 
3 | /error?error_message=test&error_type=..%2F..%2Fimages%2Fevil.html | 400 | 62 | 12ms | 
4 | /error?error_message=test&error_type=images%2Fevil.html | 500 | 265 | 13ms | 
5 | /error?error_message=test&error_type=..%2Fstatic%2Fimages%2Fevil.html | 500 | 265 | 13ms | 

[info] multi-packet summary: requests=5, sent=5, responses=5, filtered=0, errors=0, status=map[200:2 400:1 500:2]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/18_do_http_request_include_paths/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/18_do_http_request_include_paths/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/18_do_http_request_include_paths/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/18_do_http_request_include_paths/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/18_do_http_request_include_paths/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/18_do_http_request_include_paths/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/18_do_http_request_include_paths/manifest.json)
