# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuFG4svO5Awk8y1IULF7mBNf5p
- **Identifier**: probe_endpoints_packet

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 4
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 3000
max-requests: 100
method: GET
packet: "GET {{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 79f7c1a5-3275-4058-93f6-ca5446e312c2
timeout: 10
variables:
    path:
        - /info
        - /starttime
        - /register
        - /login
        - /user/1
        - /users
        - /profile
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 129,
      "duration_ms": 30,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/info",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /info HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 69,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"81-4nWZx0jZEBbfqUMTg+MesYO2SLM\"\r\nDate: Wed, 02 Dec 2026 06:20:46 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 129\r\n\r\n\n        \u003ch1\u003eInfo\u003c/h1\u003e\n        \u003cp\u003eTotal users: 1\u003c/p\u003e\n        \u003cp\u003eappStartTimestamp: 1796192389 | 2026-12-02T06:19:49.000Z\u003c/p\u003e\n    ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3445624029.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"81-4nWZx0jZEBbfqUMTg+MesYO2SLM\"\r\nDate: Wed, 02 Dec 2026 06:20:46 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 129\r\n\r\n\n        \u003ch1\u003eInfo\u003c/h1\u003e\n        \u003cp\u003eTotal users: 1\u003c/p\u003e\n        \u003cp\u003eappStartTimestamp: 1796192389 | 2026-12-02T06:19:49.000Z\u003c/p\u003e\n    ",
      "response_received": true,
      "response_size": 358,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/info"
    },
    {
      "artifact_error": null,
      "body_size": 10,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/starttime",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /starttime HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 74,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"a-nr6NfLA8ybfw2Ib/8l6vvQPI2Yg\"\r\nDate: Wed, 02 Dec 2026 06:20:46 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 10\r\n\r\n1796192389",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2880483832.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"a-nr6NfLA8ybfw2Ib/8l6vvQPI2Yg\"\r\nDate: Wed, 02 Dec 2026 06:20:46 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 10\r\n\r\n1796192389",
      "response_received": true,
      "response_size": 237,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/starttime"
    },
    {
      "artifact_error": null,
      "body_size": 2036,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/register",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /register HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 73,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"7f4-JPAOwKGXRwFfURYDpRReY7YrEEA\"\r\nDate: Wed, 02 Dec 2026 06:20:46 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 2036\r\n\r\n\n        \u003c!DOCTYPE html\u003e\n        \u003chtml lang=\"en\"\u003e\n        \u003chead\u003e\n            \u003cmeta charset=\"UTF-8\"\u003e\n            \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n            \u003ctitle\u003eRegister\u003c/title\u003e\n            \u003cscript src=\"https://code.jquery.com/jquery-3.6.0.min.js\"\u003e\u003c/script\u003e\n            \u003cscript\u003e\n                $(document).ready(function() {\n                    $('#registerForm').on('submit', function(event) {\n                        event.preventDefault();\n\n                        const username = $('#username').val();\n                        const password = $('#password').val();\n\n                        $.ajax({\n                            url: '/register',\n                            type: 'POST',\n                            dataType: 'json',\n                            data: { username: username, password: password },\n                            success: function(response) {\n                                alert('Registration successful! ' + response.message);\n                                window.location.href = '/login';\n                            },\n                            error: function(xhr, status, error) {\n                                alert('Registration failed: ' + xhr.responseText);\n                            }\n                        });\n                    });\n                });\n            \u003c/script\u003e\n        \u003c/head\u003e\n        \u003cbody\u003e\n            \u003ch1\u003eRegister\u003c/h1\u003e\n            \u003cp\u003e1st user to register here was at: 2026-12-02T06:19:49.000Z (Unix timestamp: 1796192389)\u003c/p\u003e\n            \u003cform id=\"registerForm\"\u003e\n                \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n                \u003cinput type=\"text\" name=\"username\" id=\"username\" required\u003e\n                \u003cbr\u003e\n                \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n                \u003cinput type=\"password\" name=\"password\" id=\"password\" required\u003e\n                \u003cbr\u003e\n                \u003cbutton type=\"submit\"\u003eRegister\u003c/button\u003e\n            \u003c/form\u003e\n            \u003ca href=\"/login\"\u003eLogin\u003c/a\u003e\n        \u003c/body\u003e\n        \u003c/html\u003e\n    ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1530427405.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"7f4-JPAOwKGXRwFfURYDpRReY7YrEEA\"\r\nDate: Wed, 02 Dec 2026 06:20:46 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 2036\r\n\r\n\n        \u003c!DOCTYPE html\u003e\n        \u003chtml lang=\"en\"\u003e\n        \u003chead\u003e\n            \u003cmeta charset=\"UTF-8\"\u003e\n            \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n            \u003ctitle\u003eRegister\u003c/title\u003e\n            \u003cscript src=\"https://code.jquery.com/jquery-3.6.0.min.js\"\u003e\u003c/script\u003e\n            \u003cscript\u003e\n                $(document).ready(function() {\n                    $('#registerForm').on('submit', function(event) {\n                        event.preventDefault();\n\n                        const username = $('#username').val();\n                        const password = $('#password').val();\n\n                        $.ajax({\n                            url: '/register',\n                            type: 'POST',\n                            dataType: 'json',\n                            data: { username: username, password: password },\n                            success: function(response) {\n                                alert('Registration successful! ' + response.message);\n                                window.location.href = '/login';\n                            },\n                            error: function(xhr, status, error) {\n                                alert('Registration failed: ' + xhr.responseText);\n                            }\n                        });\n                    });\n                });\n            \u003c/script\u003e\n        \u003c/head\u003e\n        \u003cbody\u003e\n            \u003ch1\u003eRegister\u003c/h1\u003e\n            \u003cp\u003e1st user to register here was at: 2026-12-02T06:19:49.000Z (Unix timestamp: 1796192389)\u003c/p\u003e\n            \u003cform id=\"registerForm\"\u003e\n                \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n                \u003cinput type=\"text\" name=\"username\" id=\"username\" required\u003e\n                \u003cbr\u003e\n                \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n                \u003cinput type=\"password\" name=\"password\" id=\"password\" required\u003e\n                \u003cbr\u003e\n                \u003cbutton type=\"submit\"\u003eRegister\u003c/button\u003e\n            \u003c/form\u003e\n            \u003ca href=\"/login\"\u003eLogin\u003c/a\u003e\n        \u003c/body\u003e\n        \u003c/html\u003e\n    ",
      "response_received": true,
      "response_size": 2267,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/register"
    },
    {
      "artifact_error": null,
      "body_size": 525,
      "duration_ms": 34,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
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
      "request": "GET /login HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 70,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"20d-/fZdd72TXaD9vDuFsxKq+H1FB+U\"\r\nDate: Wed, 02 Dec 2026 06:20:46 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 525\r\n\r\n\n        \u003ch1\u003eLogin\u003c/h1\u003e\n        \u003cp\u003e1st user to register here was at: 2026-12-02T06:19:49.000Z (Unix timestamp: 1796192389)\u003c/p\u003e\n        \u003cform action=\"/login\" method=\"post\"\u003e\n            \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n            \u003cinput type=\"text\" name=\"username\" id=\"username\" required\u003e\n            \u003cbr\u003e\n            \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n            \u003cinput type=\"password\" name=\"password\" id=\"password\" required\u003e\n            \u003cbr\u003e\n            \u003cbutton type=\"submit\"\u003eLogin\u003c/button\u003e\n        \u003c/form\u003e\n    ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3275861145.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nX-Powered-By: Express\r\nContent-Type: text/html; charset=utf-8\r\nETag: W/\"20d-/fZdd72TXaD9vDuFsxKq+H1FB+U\"\r\nDate: Wed, 02 Dec 2026 06:20:46 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 525\r\n\r\n\n        \u003ch1\u003eLogin\u003c/h1\u003e\n        \u003cp\u003e1st user to register here was at: 2026-12-02T06:19:49.000Z (Unix timestamp: 1796192389)\u003c/p\u003e\n        \u003cform action=\"/login\" method=\"post\"\u003e\n            \u003clabel for=\"username\"\u003eUsername:\u003c/label\u003e\n            \u003cinput type=\"text\" name=\"username\" id=\"username\" required\u003e\n            \u003cbr\u003e\n            \u003clabel for=\"password\"\u003ePassword:\u003c/label\u003e\n            \u003cinput type=\"password\" name=\"password\" id=\"password\" required\u003e\n            \u003cbr\u003e\n            \u003cbutton type=\"submit\"\u003eLogin\u003c/button\u003e\n        \u003c/form\u003e\n    ",
      "response_received": true,
      "response_size": 755,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/login"
    },
    {
      "artifact_error": null,
      "body_size": 145,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/user/1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /user/1 HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 71,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Security-Policy: default-src 'none'\r\nX-Content-Type-Options: nosniff\r\nContent-Type: text/html; charset=utf-8\r\nDate: Wed, 02 Dec 2026 06:20:47 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 145\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n\u003cmeta charset=\"utf-8\"\u003e\n\u003ctitle\u003eError\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n\u003cpre\u003eCannot GET /user/1\u003c/pre\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4151099653.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Security-Policy: default-src 'none'\r\nX-Content-Type-Options: nosniff\r\nContent-Type: text/html; charset=utf-8\r\nDate: Wed, 02 Dec 2026 06:20:47 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 145\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n\u003cmeta charset=\"utf-8\"\u003e\n\u003ctitle\u003eError\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n\u003cpre\u003eCannot GET /user/1\u003c/pre\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 417,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/user/1"
    },
    {
      "artifact_error": null,
      "body_size": 144,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/users",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /users HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 70,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Security-Policy: default-src 'none'\r\nX-Content-Type-Options: nosniff\r\nContent-Type: text/html; charset=utf-8\r\nDate: Wed, 02 Dec 2026 06:20:47 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 144\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n\u003cmeta charset=\"utf-8\"\u003e\n\u003ctitle\u003eError\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n\u003cpre\u003eCannot GET /users\u003c/pre\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2639910897.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Security-Policy: default-src 'none'\r\nX-Content-Type-Options: nosniff\r\nContent-Type: text/html; charset=utf-8\r\nDate: Wed, 02 Dec 2026 06:20:47 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 144\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n\u003cmeta charset=\"utf-8\"\u003e\n\u003ctitle\u003eError\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n\u003cpre\u003eCannot GET /users\u003c/pre\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 416,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/users"
    },
    {
      "artifact_error": null,
      "body_size": 146,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/profile",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /profile HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 72,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Security-Policy: default-src 'none'\r\nX-Content-Type-Options: nosniff\r\nContent-Type: text/html; charset=utf-8\r\nDate: Wed, 02 Dec 2026 06:20:47 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 146\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n\u003cmeta charset=\"utf-8\"\u003e\n\u003ctitle\u003eError\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n\u003cpre\u003eCannot GET /profile\u003c/pre\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3611570688.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nX-Powered-By: Express\r\nContent-Security-Policy: default-src 'none'\r\nX-Content-Type-Options: nosniff\r\nContent-Type: text/html; charset=utf-8\r\nDate: Wed, 02 Dec 2026 06:20:47 GMT\r\nConnection: keep-alive\r\nKeep-Alive: timeout=5\r\nContent-Length: 146\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n\u003cmeta charset=\"utf-8\"\u003e\n\u003ctitle\u003eError\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n\u003cpre\u003eCannot GET /profile\u003c/pre\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 418,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:3000/profile"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3419536359.txt",
  "request_completed_count": 7,
  "request_count": 7,
  "request_sent_count": 7,
  "response_received_count": 7,
  "status_code_distribution": {
    "200": 4,
    "404": 3
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 7 requests, concurrent=4 ===
[info] [3/7] http://127.0.0.1:3000/register -> status=200, body=2036 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/7] http://127.0.0.1:3000/starttime -> status=200, body=10 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/7] http://127.0.0.1:3000/info -> status=200, body=129 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/7] http://127.0.0.1:3000/login -> status=200, body=525 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/7] http://127.0.0.1:3000/user/1 -> status=404, body=145 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/7] http://127.0.0.1:3000/users -> status=404, body=144 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/7] http://127.0.0.1:3000/profile -> status=404, body=146 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3419536359.txt
[info] === Batch Request Summary ===
Total: 7, Sent: 7, Responses: 7, Filtered: 0, Transport errors: 0
Status distribution: map[200:4 404:3]

--- Request #1 ---
URL: http://127.0.0.1:3000/info
Path: /info
HTTPS: false
Status: 200
Size: 129 bytes
Duration: 30ms
request #1 packet (preview):
GET /info HTTP/1.1
Host: 127.0.0.1:3000
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3445624029.txt
Response:
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"81-4nWZx0jZEBbfqUMTg+MesYO2SLM"
Date: Wed, 02 Dec 2026 06:20:46 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 129


        <h1>Info</h1>
        <p>Total users: 1</p>
        <p>appStartTimestamp: 1796192389 | 2026-12-02T06:19:49.000Z</p>
    

--- Request #2 ---
URL: http://127.0.0.1:3000/starttime
Path: /starttime
HTTPS: false
Status: 200
Size: 10 bytes
Duration: 21ms
request #2 packet (preview):
GET /starttime HTTP/1.1
Host: 127.0.0.1:3000
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2880483832.txt
Response:
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"a-nr6NfLA8ybfw2Ib/8l6vvQPI2Yg"
Date: Wed, 02 Dec 2026 06:20:46 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 10

1796192389

--- Request #3 ---
URL: http://127.0.0.1:3000/register
Path: /register
HTTPS: false
Status: 200
Size: 2036 bytes
Duration: 11ms
request #3 packet (preview):
GET /register HTTP/1.1
Host: 127.0.0.1:3000
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1530427405.txt
Response:
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"7f4-JPAOwKGXRwFfURYDpRReY7YrEEA"
Date: Wed, 02 Dec 2026 06:20:46 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 2036


        <!DOCTYPE html>
        <html lang="en">
        <head>
            <meta charset="UTF-8">
            <meta name="viewport" content="width=device-width, initial-scale=1.0">
            <title>Register</title>
            <script src="https://code.jquery.com/jquery-3.6.0.min.js"></script>
            <script>
                $(document).ready(function() {
                    $('#registerForm').on('submit', function(event) {
                        event.preventDefault();

                        const username = $('#username').val();
                        const password = $('#password').val();

                        $.ajax({
                            url: '/register',
                            type: 'POST',
                            dataType: 'json',
                            data: { username: username, password: password },
                            success: function(response) {
                                alert('Registration successful! ' + response.message);
                                window.location.href = '/login';
                            },
                            error: function(xhr, status, error) {
                                alert('Registration failed: ' + xhr.responseText);
                            }
                        });
                    });
                });
            </script>
        </head>
        <body>
            <h1>Register</h1>
            <p>1st user to register here was at: 2026-12-02T06:19:49.000Z (Unix timestamp: 1796192389)</p>
            <form id="registerForm">
                <label for="username">Username:</label>
                <input type="text" name="username" id="username" required>
                <br>
                <label for="password">Password:</label>
                <input type="password" name="password" id="password" required>
                <br>
                <button type="submit">Register</button>
            </form>
            <a href="/login">Login</a>
        </body>
        </html>
    

--- Request #4 ---
URL: http://127.0.0.1:3000/login
Path: /login
HTTPS: false
Status: 200
Size: 525 bytes
Duration: 34ms
request #4 packet (preview):
GET /login HTTP/1.1
Host: 127.0.0.1:3000
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3275861145.txt
Response:
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"20d-/fZdd72TXaD9vDuFsxKq+H1FB+U"
Date: Wed, 02 Dec 2026 06:20:46 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 525


        <h1>Login</h1>
        <p>1st user to register here was at: 2026-12-02T06:19:49.000Z (Unix timestamp: 1796192389)</p>
        <form action="/login" method="post">
            <label for="username">Username:</label>
            <input type="text" name="username" id="username" required>
            <br>
            <label for="password">Password:</label>
            <input type="password" name="password" id="password" required>
            <br>
            <button type="submit">Login</button>
        </form>
    

--- Request #5 ---
URL: http://127.0.0.1:3000/user/1
Path: /user/1
HTTPS: false
Status: 404
Size: 145 bytes
Duration: 22ms
request #5 packet (preview):
GET /user/1 HTTP/1.1
Host: 127.0.0.1:3000
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4151099653.txt
Response:
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Security-Policy: default-src 'none'
X-Content-Type-Options: nosniff
Content-Type: text/html; charset=utf-8
Date: Wed, 02 Dec 2026 06:20:47 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 145

<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Error</title>
</head>
<body>
<pre>Cannot GET /user/1</pre>
</body>
</html>


--- Request #6 ---
URL: http://127.0.0.1:3000/users
Path: /users
HTTPS: false
Status: 404
Size: 144 bytes
Duration: 13ms
request #6 packet (preview):
GET /users HTTP/1.1
Host: 127.0.0.1:3000
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2639910897.txt
Response:
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Security-Policy: default-src 'none'
X-Content-Type-Options: nosniff
Content-Type: text/html; charset=utf-8
Date: Wed, 02 Dec 2026 06:20:47 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 144

<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Error</title>
</head>
<body>
<pre>Cannot GET /users</pre>
</body>
</html>


--- Request #7 ---
URL: http://127.0.0.1:3000/profile
Path: /profile
HTTPS: false
Status: 404
Size: 146 bytes
Duration: 14ms
request #7 packet (preview):
GET /profile HTTP/1.1
Host: 127.0.0.1:3000
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3611570688.txt
Response:
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Security-Policy: default-src 'none'
X-Content-Type-Options: nosniff
Content-Type: text/html; charset=utf-8
Date: Wed, 02 Dec 2026 06:20:47 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 146

<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Error</title>
</head>
<body>
<pre>Cannot GET /profile</pre>
</body>
</html>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /info | 200 | 129 | 30ms | 
2 | /starttime | 200 | 10 | 21ms | 
3 | /register | 200 | 2036 | 11ms | 
4 | /login | 200 | 525 | 34ms | 
5 | /user/1 | 404 | 145 | 22ms | 
6 | /users | 404 | 144 | 13ms | 
7 | /profile | 404 | 146 | 14ms | 

[info] multi-packet summary: requests=7, sent=7, responses=7, filtered=0, errors=0, status=map[200:4 404:3]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/3_do_http_request_probe_endpoints_packet/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/3_do_http_request_probe_endpoints_packet/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/3_do_http_request_probe_endpoints_packet/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/3_do_http_request_probe_endpoints_packet/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/3_do_http_request_probe_endpoints_packet/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/3_do_http_request_probe_endpoints_packet/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/3_do_http_request_probe_endpoints_packet/manifest.json)
