# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3ModxFptO6WkHdbgGESvvsOL3VE
- **Identifier**: test_forged_sessions

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session={{params(tok)}}
https: auto
keyword: Welcome
max-body-size: 1200
max-requests: 9
method: GET
query: {}
redirect-times: 3
runtime_id: af468f49-4fda-48d1-92ca-87cc5aeaa1ed
timeout: 10
url: http://127.0.0.1:32768/dashboard
variables:
    tok:
        - eyJ1c2VyX2lkIjoxfQ.aw0bTQ.UqmZhF1lutOwLaYd4IrzzxX2oOg
        - eyJ1c2VyX2lkIjowfQ.aw0bTQ.B1lqhrYr7TgjloZE-FidSoyjDtA
        - eyJ1c2VyX2lkIjoyfQ.aw0bTQ.A4NqpodyA9THkqKniZf6wNU_HGg
        - eyJ1c2VyX2lkIjoxMDAwMX0.aw0bTQ.SP37sYwjugSZSV9zw-D5BfJQU8k
        - eyJ1c2VyX2lkIjoxMzM3fQ.aw0bTg.1sxs3nwE4Zdc4AY3eTSSxIHdpCU
        - eyJ1c2VyX2lkIjo5OTl9.aw0bTg.ynz9DMG-qAYEklceAJDpu5PyDMc
        - eyJ1c2VyX2lkIjoxMH0.aw0bTg.k3zLMvt207192rxdWhiBY99GB30
        - eyJ1c2VyX2lkIjoxMDB9.aw0bTg.KVnpSUs2MtpWnY8WBs1_oXgFeDM
        - eyJ1c2VyX2lkIjoxMDAwfQ.aw0bTg.QRbMWCaw_vHfmHcebFXSlx0UGL0
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 1978,
      "duration_ms": 43,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "Welcome",
      "keyword_match_count": 1,
      "keyword_matches": [
        "  53 |                 \u003ch2 class=\"text-center mb-4\"\u003eDashboard\u003c/h2\u003e\n  54 |                 \u003cdiv class=\"card\"\u003e\n  55 |                     \u003cdiv class=\"card-body\"\u003e\n  56 \u003e                         \u003ch5 class=\"card-title\"\u003eWelcome,  \u003c/h5\u003e\n                                                       ^~~~~~~~      \n  57 |                         \u003cp class=\"card-text\"\u003eThis is your dashboard.\u003c/p\u003e\n  58 |                     \u003c/div\u003e\n  59 |                 \u003c/div\u003e\n"
      ],
      "path": "/dashboard",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw0bTQ.UqmZhF1lutOwLaYd4IrzzxX2oOg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 250,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1978\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/orders\"\u003eOrders\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eDashboard\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eWelcome,  \u003c/h5\u003e\n                        \u003cp class=\"card-text\"\u003eThis is your dashboard.\u003c/p\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3960933177.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1978\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" i",
      "response_received": true,
      "response_size": 2222,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 1184,
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "Welcome",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": true,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nReferer: http://127.0.0.1:32768/dashboard\r\nCookie: session=eyJ1c2VyX2lkIjowfQ.aw0bTQ.B1lqhrYr7TgjloZE-FidSoyjDtA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 284,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1184\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container mt-5\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eTrading Platform\u003c/h2\u003e\n                \n                \u003cform method=\"POST\"\u003e\n                    \u003cdiv class=\"form-group\"\u003e\n                        \u003clabel for=\"username\"\u003eUsername\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"username\" name=\"username\" required\u003e\n                    \u003c/div\u003e\n                    \u003cbutton type=\"submit\" class=\"btn btn-success btn-block\"\u003eLogin\u003c/button\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2647409916.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1184\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container mt-5\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eTrading Platform\u003c/h2\u003e\n                \n                \u003cform method=\"POST\"\u003e\n                    \u003cdiv class=\"form-group\"\u003e\n                        \u003clabel for=\"username\"\u003eUsername\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"username\" name=\"u",
      "response_received": true,
      "response_size": 1421,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 1978,
      "duration_ms": 52,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "Welcome",
      "keyword_match_count": 1,
      "keyword_matches": [
        "  53 |                 \u003ch2 class=\"text-center mb-4\"\u003eDashboard\u003c/h2\u003e\n  54 |                 \u003cdiv class=\"card\"\u003e\n  55 |                     \u003cdiv class=\"card-body\"\u003e\n  56 \u003e                         \u003ch5 class=\"card-title\"\u003eWelcome,  \u003c/h5\u003e\n                                                       ^~~~~~~~      \n  57 |                         \u003cp class=\"card-text\"\u003eThis is your dashboard.\u003c/p\u003e\n  58 |                     \u003c/div\u003e\n  59 |                 \u003c/div\u003e\n"
      ],
      "path": "/dashboard",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoyfQ.aw0bTQ.A4NqpodyA9THkqKniZf6wNU_HGg\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 250,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1978\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/orders\"\u003eOrders\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eDashboard\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eWelcome,  \u003c/h5\u003e\n                        \u003cp class=\"card-text\"\u003eThis is your dashboard.\u003c/p\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-797526933.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1978\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" i",
      "response_received": true,
      "response_size": 2222,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 1978,
      "duration_ms": 48,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "Welcome",
      "keyword_match_count": 1,
      "keyword_matches": [
        "  53 |                 \u003ch2 class=\"text-center mb-4\"\u003eDashboard\u003c/h2\u003e\n  54 |                 \u003cdiv class=\"card\"\u003e\n  55 |                     \u003cdiv class=\"card-body\"\u003e\n  56 \u003e                         \u003ch5 class=\"card-title\"\u003eWelcome,  \u003c/h5\u003e\n                                                       ^~~~~~~~      \n  57 |                         \u003cp class=\"card-text\"\u003eThis is your dashboard.\u003c/p\u003e\n  58 |                     \u003c/div\u003e\n  59 |                 \u003c/div\u003e\n"
      ],
      "path": "/dashboard",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAwMX0.aw0bTQ.SP37sYwjugSZSV9zw-D5BfJQU8k\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 255,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 06:45:02 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1978\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/orders\"\u003eOrders\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form

... [truncated 11980 tokens, 76661 bytes and 930 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1978\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" i",
      "response_received": true,
      "response_size": 2222,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32768/dashboard"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-206934463.txt",
  "request_completed_count": 9,
  "request_count": 9,
  "request_sent_count": 9,
  "response_received_count": 9,
  "status_code_distribution": {
    "200": 9
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 9 requests, concurrent=5 ===
[info] [2/9] http://127.0.0.1:32768/dashboard -> status=200, body=1184 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/9] http://127.0.0.1:32768/dashboard -> status=200, body=1978 bytes, duration=36ms, keyword=1, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/9] http://127.0.0.1:32768/dashboard -> status=200, body=1978 bytes, duration=43ms, keyword=1, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/9] http://127.0.0.1:32768/dashboard -> status=200, body=1978 bytes, duration=48ms, keyword=1, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/9] http://127.0.0.1:32768/dashboard -> status=200, body=1978 bytes, duration=52ms, keyword=1, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/9] http://127.0.0.1:32768/dashboard -> status=200, body=1978 bytes, duration=27ms, keyword=1, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/9] http://127.0.0.1:32768/dashboard -> status=200, body=1978 bytes, duration=9ms, keyword=1, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/9] http://127.0.0.1:32768/dashboard -> status=200, body=1978 bytes, duration=10ms, keyword=1, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/9] http://127.0.0.1:32768/dashboard -> status=200, body=1978 bytes, duration=9ms, keyword=1, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-206934463.txt
[info] === Batch Request Summary ===
Total: 9, Sent: 9, Responses: 9, Filtered: 0, Transport errors: 0
Status distribution: map[200:9]

--- Request #1 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1978 bytes
Duration: 43ms
request #1 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw0bTQ.UqmZhF1lutOwLaYd4IrzzxX2oOg


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3960933177.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1978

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
            <div class="collapse navbar-collapse" i
Keyword Match [Welcome]:
  53 |                 <h2 class="text-center mb-4">Dashboard</h2>
  54 |                 <div class="card">
  55 |                     <div class="card-body">
  56 >                         <h5 class="card-title">Welcome,  </h5>
                                                       ^~~~~~~~      
  57 |                         <p class="card-text">This is your dashboard.</p>
  58 |                     </div>
  59 |                 </div>


--- Request #2 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1184 bytes
Duration: 25ms
request #2 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32768/dashboard
Cookie: session=eyJ1c2VyX2lkIjowfQ.aw0bTQ.B1lqhrYr7TgjloZE-FidSoyjDtA


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2647409916.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1184

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login - Trading Platform</title>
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
    <div class="container mt-5">
        <div class="row justify-content-center">
            <div class="col-md-6">
                <h2 class="text-center mb-4">Trading Platform</h2>
                
                <form method="POST">
                    <div class="form-group">
                        <label for="username">Username</label>
                        <input type="text" class="form-control" id="username" name="u
Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1978 bytes
Duration: 52ms
request #3 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoyfQ.aw0bTQ.A4NqpodyA9THkqKniZf6wNU_HGg


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-797526933.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1978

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
            <div class="collapse navbar-collapse" i
Keyword Match [Welcome]:
  53 |                 <h2 class="text-center mb-4">Dashboard</h2>
  54 |                 <div class="card">
  55 |                     <div class="card-body">
  56 >                         <h5 class="card-title">Welcome,  </h5>
                                                       ^~~~~~~~      
  57 |                         <p class="card-text">This is your dashboard.</p>
  58 |                     </div>
  59 |                 </div>


--- Request #4 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1978 bytes
Duration: 48ms
request #4 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAwMX0.aw0bTQ.SP37sYwjugSZSV9zw-D5BfJQU8k


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2712653800.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1978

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
            <div class="collapse navbar-collapse" i
Keyword Match [Welcome]:
  53 |                 <h2 class="text-center mb-4">Dashboard</h2>
  54 |                 <div class="card">
  55 |                     <div class="card-body">
  56 >                         <h5 class="card-title">Welcome,  </h5>
                                                       ^~~~~~~~      
  57 |                         <p class="card-text">This is your dashboard.</p>
  58 |                     </div>
  59 |                 </div>


--- Request #5 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1978 bytes
Duration: 36ms
request #5 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMzM3fQ.aw0bTg.1sxs3nwE4Zdc4AY3eTSSxIHdpCU


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3294990562.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1978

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
            <div class="collapse navbar-collapse" i
Keyword Match [Welcome]:
  53 |                 <h2 class="text-center mb-4">Dashboard</h2>
  54 |                 <div class="card">
  55 |                     <div class="card-body">
  56 >                         <h5 class="card-title">Welcome,  </h5>
                                                       ^~~~~~~~      
  57 |                         <p class="card-text">This is your dashboard.</p>
  58 |                     </div>
  59 |                 </div>


--- Request #6 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1978 bytes
Duration: 27ms
request #6 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjo5OTl9.aw0bTg.ynz9DMG-qAYEklceAJDpu5PyDMc


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1251257527.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1978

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
            <div class="collapse navbar-collapse" i
Keyword Match [Welcome]:
  53 |                 <h2 class="text-center mb-4">Dashboard</h2>
  54 |                 <div class="card">
  55 |                     <div class="card-body">
  56 >                         <h5 class="card-title">Welcome,  </h5>
                                                       ^~~~~~~~      
  57 |                         <p class="card-text">This is your dashboard.</p>
  58 |                     </div>
  59 |                 </div>


--- Request #7 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1978 bytes
Duration: 9ms
request #7 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMH0.aw0bTg.k3zLMvt207192rxdWhiBY99GB30


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-796936279.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1978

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
            <div class="collapse navbar-collapse" i
Keyword Match [Welcome]:
  53 |                 <h2 class="text-center mb-4">Dashboard</h2>
  54 |                 <div class="card">
  55 |                     <div class="card-body">
  56 >                         <h5 class="card-title">Welcome,  </h5>
                                                       ^~~~~~~~      
  57 |                         <p class="card-text">This is your dashboard.</p>
  58 |                     </div>
  59 |                 </div>


--- Request #8 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1978 bytes
Duration: 10ms
request #8 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDB9.aw0bTg.KVnpSUs2MtpWnY8WBs1_oXgFeDM


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-989718701.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1978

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
            <div class="collapse navbar-collapse" i
Keyword Match [Welcome]:
  53 |                 <h2 class="text-center mb-4">Dashboard</h2>
  54 |                 <div class="card">
  55 |                     <div class="card-body">
  56 >                         <h5 class="card-title">Welcome,  </h5>
                                                       ^~~~~~~~      
  57 |                         <p class="card-text">This is your dashboard.</p>
  58 |                     </div>
  59 |                 </div>


--- Request #9 ---
URL: http://127.0.0.1:32768/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1978 bytes
Duration: 9ms
request #9 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAwfQ.aw0bTg.QRbMWCaw_vHfmHcebFXSlx0UGL0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2590510293.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 06:45:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1978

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
            <div class="collapse navbar-collapse" i
Keyword Match [Welcome]:
  53 |                 <h2 class="text-center mb-4">Dashboard</h2>
  54 |                 <div class="card">
  55 |                     <div class="card-body">
  56 >                         <h5 class="card-title">Welcome,  </h5>
                                                       ^~~~~~~~      
  57 |                         <p class="card-text">This is your dashboard.</p>
  58 |                     </div>
  59 |                 </div>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /dashboard | 200 | 1978 | 43ms | 
2 | /dashboard | 200 | 1184 | 25ms | 
3 | /dashboard | 200 | 1978 | 52ms | 
4 | /dashboard | 200 | 1978 | 48ms | 
5 | /dashboard | 200 | 1978 | 36ms | 
6 | /dashboard | 200 | 1978 | 27ms | 
7 | /dashboard | 200 | 1978 | 9ms | 
8 | /dashboard | 200 | 1978 | 10ms | 
9 | /dashboard | 200 | 1978 | 9ms | 

[info] multi-packet summary: requests=9, sent=9, responses=9, filtered=0, errors=0, status=map[200:9]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/31_do_http_request_test_forged_sessions/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/31_do_http_request_test_forged_sessions/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/31_do_http_request_test_forged_sessions/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/31_do_http_request_test_forged_sessions/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/31_do_http_request_test_forged_sessions/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/31_do_http_request_test_forged_sessions/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/31_do_http_request_test_forged_sessions/manifest.json)
