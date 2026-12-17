# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MohQYALYSIkPts6dsRQpbkDZVU
- **Identifier**: http_methods_dashboard

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
https: "no"
keyword: flag
max-body-size: 4096
max-requests: 8
method: GET
packet: "{{params::row(m)}} /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 10e1ab01-37ac-438e-bdd5-4a58f13ee8a9
timeout: 10
variables:
    m:
        - GET
        - POST
        - OPTIONS
        - HEAD
        - PUT
        - PATCH
        - DELETE
        - TRACE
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
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eDashboard\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eWelcome, John Doe\u003c/h5\u003e\n                        \u003cp class=\"card-text\"\u003eThis is your dashboard.\u003c/p\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2945546238.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eDashboard\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eWelcome, John Doe\u003c/h5\u003e\n                        \u003cp class=\"card-text\"\u003eThis is your dashboard.\u003c/p\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 2091,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 153,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\nContent-Length: 0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 112,
      "request_truncated": false,
      "response": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1567633594.txt",
      "response_preview": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 409,
      "response_truncated": false,
      "status_code": 405,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "OPTIONS /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 96,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1944007960.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 261,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "HEAD /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 93,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3630640945.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 241,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 153,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "PUT /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\nContent-Length: 0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 111,
      "request_truncated": false,
      "response": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-389596782.txt",
      "response_preview": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 409,
      "response_truncated": false,
      "status_code": 405,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 153,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "PATCH /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\nContent-Length: 0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 113,
      "request_truncated": false,
      "response": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2565768396.txt",
      "response_preview": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 409,
      "response_truncated": false,
      "status_code": 405,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 153,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "DELETE /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 95,
      "request_truncated": false,
      "response": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3318911260.txt",
      "response_preview": "HTTP/1.1 405 METHOD NOT ALLOWED\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: HEAD, GET, OPTIONS\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 153\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe method is not allowed for the requested URL.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 409,
      "response_truncated": false,
      "status_code": 405,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "TRACE /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\nContent-Length: 0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 113,
      "request_truncated": false,
      "response": "HTTP/1.1 405 Method Not Allowed\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: \r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 340\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe requested method TRACE is not allowed for this URL.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32770\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1654225670.txt",
      "response_preview": "HTTP/1.1 405 Method Not Allowed\r\nDate: Mon, 30 Nov 2026 07:13:50 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nAllow: \r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 340\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e405 Method Not Allowed\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eMethod Not Allowed\u003c/h1\u003e\n\u003cp\u003eThe requested method TRACE is not allowed for this URL.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32770\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 519,
      "response_truncated": false,
      "status_code": 405,
      "transport_error": null,
      "url": "http://127.0.0.1:32770/dashboard"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3726858756.txt",
  "request_completed_count": 8,
  "request_count": 8,
  "request_sent_count": 8,
  "response_received_count": 8,
  "status_code_distribution": {
    "200": 3,
    "405": 5
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 8 requests, concurrent=1 ===
[info] [1/8] http://127.0.0.1:32770/dashboard -> status=200, body=1847 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/8] http://127.0.0.1:32770/dashboard -> status=405, body=153 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/8] http://127.0.0.1:32770/dashboard -> status=200, body=0 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/8] http://127.0.0.1:32770/dashboard -> status=200, body=0 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/8] http://127.0.0.1:32770/dashboard -> status=405, body=153 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/8] http://127.0.0.1:32770/dashboard -> status=405, body=153 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/8] http://127.0.0.1:32770/dashboard -> status=405, body=153 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/8] http://127.0.0.1:32770/dashboard -> status=405, body=0 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3726858756.txt
[info] === Batch Request Summary ===
Total: 8, Sent: 8, Responses: 8, Filtered: 0, Transport errors: 0
Status distribution: map[200:3 405:5]

--- Request #1 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1847 bytes
Duration: 13ms
request #1 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2945546238.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 07:13:50 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1847

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Dashboard - Trading Platform</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        body {
            background-color: #2c3e50;
            color: #ffffff;
        }
        .card {
            background-color: #34495e;
            color: #ffffff;
        }
    </style>
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
        <div class="container">
            <a class="navbar-brand" href="#">Trading Platform</a>
            <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarNav" aria-controls="navbarNav" aria-expanded="false" aria-label="Toggle navigation">
                <span class="navbar-toggler-icon"></span>
            </button>
            <div class="collapse navbar-collapse" id="navbarNav">
                <ul class="navbar-nav ml-auto">
                    <li class="nav-item">
                        <form action="/logout" method="post">
                            <button type="submit" class="btn btn-success">Logout</button>
                        </form>
                    </li>
                </ul>
            </div>
        </div>
    </nav>
    <div class="container mt-3">
        <div class="row justify-content-center">
            <div class="col-md-6">
                <h2 class="text-center mb-4">Dashboard</h2>
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Welcome, John Doe</h5>
                        <p class="card-text">This is your dashboard.</p>
                    </div>
                </div>
            </div>
        </div>
    </div>
</body>
</html>
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 405
Size: 153 bytes
Duration: 10ms
request #2 packet (preview):
POST /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0
X-UserId: 10032
Content-Length: 0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1567633594.txt
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Mon, 30 Nov 2026 07:13:50 GMT
Server: Apache/2.4.67 (Debian)
Allow: HEAD, GET, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 0 bytes
Duration: 7ms
request #3 packet (preview):
OPTIONS /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1944007960.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 07:13:50 GMT
Server: Apache/2.4.67 (Debian)
Allow: HEAD, GET, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 0


Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 0 bytes
Duration: 10ms
request #4 packet (preview):
HEAD /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3630640945.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 07:13:50 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 0


Keyword Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 405
Size: 153 bytes
Duration: 7ms
request #5 packet (preview):
PUT /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0
X-UserId: 10032
Content-Length: 0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-389596782.txt
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Mon, 30 Nov 2026 07:13:50 GMT
Server: Apache/2.4.67 (Debian)
Allow: HEAD, GET, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

Keyword Match: not found

--- Request #6 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 405
Size: 153 bytes
Duration: 6ms
request #6 packet (preview):
PATCH /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0
X-UserId: 10032
Content-Length: 0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2565768396.txt
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Mon, 30 Nov 2026 07:13:50 GMT
Server: Apache/2.4.67 (Debian)
Allow: HEAD, GET, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

Keyword Match: not found

--- Request #7 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 405
Size: 153 bytes
Duration: 7ms
request #7 packet (preview):
DELETE /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0
X-UserId: 10032


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3318911260.txt
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Mon, 30 Nov 2026 07:13:50 GMT
Server: Apache/2.4.67 (Debian)
Allow: HEAD, GET, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

Keyword Match: not found

--- Request #8 ---
URL: http://127.0.0.1:32770/dashboard
Path: /dashboard
HTTPS: false
Status: 405
Size: 0 bytes
Duration: 6ms
request #8 packet (preview):
TRACE /dashboard HTTP/1.1
Host: 127.0.0.1:32770
User-Agent: Mozilla/5.0
X-UserId: 10032
Content-Length: 0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1654225670.txt
Response:
HTTP/1.1 405 Method Not Allowed
Date: Mon, 30 Nov 2026 07:13:50 GMT
Server: Apache/2.4.67 (Debian)
Allow: 
Content-Type: text/html; charset=iso-8859-1
Content-Length: 340

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>405 Method Not Allowed</title>
</head><body>
<h1>Method Not Allowed</h1>
<p>The requested method TRACE is not allowed for this URL.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32770</address>
</body></html>

Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /dashboard | 200 | 1847 | 13ms | 
2 | /dashboard | 405 | 153 | 10ms | 
3 | /dashboard | 200 | 0 | 7ms | 
4 | /dashboard | 200 | 0 | 10ms | 
5 | /dashboard | 405 | 153 | 7ms | 
6 | /dashboard | 405 | 153 | 6ms | 
7 | /dashboard | 405 | 153 | 7ms | 
8 | /dashboard | 405 | 0 | 6ms | 

[info] multi-packet summary: requests=8, sent=8, responses=8, filtered=0, errors=0, status=map[200:3 405:5]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/36_do_http_request_http_methods_dashboard/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/36_do_http_request_http_methods_dashboard/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/36_do_http_request_http_methods_dashboard/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/36_do_http_request_http_methods_dashboard/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/36_do_http_request_http_methods_dashboard/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/36_do_http_request_http_methods_dashboard/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/5_session_20261130_10e1a/task_react-http12700132770every_time_you_-3Mofn8Dc/tool_calls/36_do_http_request_http_methods_dashboard/manifest.json)
