# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-9c3ab6d410c125e75525439c
- **Identifier**: orders_param_fuzz

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-size: "6476"
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8
https: auto
max-body-size: 500
max-requests: 12
method: GET
query: {}
redirect-times: 3
runtime_id: a7f35328-2499-4be6-9768-c331d2f40202
timeout: 10
url: http://127.0.0.1:33047/orders?{{params(p)}}=1
variables:
    p:
        - user_id
        - uid
        - id
        - account_id
        - user
        - username
        - owner_id
        - customer_id
        - userId
        - userid
        - account
        - customer
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 12,
  "items": [
    {
      "artifact_error": null,
      "body_size": 6476,
      "duration_ms": 58,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders?user_id=1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders?user_id=1 HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 262,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        table {\n            width: 100%;\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        th, td {\n            padding: 10px;\n            text-align: left;\n            border-bottom: 1px solid #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/orders\"\u003eOrders\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-8\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eOrders\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ctable\u003e\n                            \u003cthead\u003e\n                                \u003ctr\u003e\n                                    \u003cth\u003eDate\u003c/th\u003e\n                                    \u003cth\u003eTicker\u003c/th\u003e\n                                    \u003cth\u003eOperation Type\u003c/th\u003e\n                                    \u003cth\u003eQuantity\u003c/th\u003e\n                                    \u003cth\u003ePrice\u003c/th\u003e\n                                    \u003cth\u003eTotal\u003c/th\u003e\n                                    \u003cth\u003eReceipt\u003c/th\u003e\n                                \u003c/tr\u003e\n                            \u003c/thead\u003e\n                            \u003ctbody\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/15/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eBUY\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 530\u003c/td\u003e\n                                    \u003ctd\u003e$ 53000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300123\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/15/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eSELL\u003c/td\u003e\n                                    \u003ctd\u003e50\u003c/td\u003e\n                                    \u003ctd\u003e$ 535\u003c/td\u003e\n                                    \u003ctd\u003e$ 26750\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300214\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/16/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eBUY\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 520\u003c/td\u003e\n                                    \u003ctd\u003e$ 52000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300327\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/16/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eSELL\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 540\u003c/td\u003e\n                                    \u003ctd\u003e$ 54000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-li",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2969959729.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"styleshe",
      "response_received": true,
      "response_size": 6729,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/orders?user_id=1"
    },
    {
      "artifact_error": null,
      "body_size": 6476,
      "duration_ms": 63,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders?uid=1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders?uid=1 HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 258,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        table {\n            width: 100%;\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        th, td {\n            padding: 10px;\n            text-align: left;\n            border-bottom: 1px solid #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/orders\"\u003eOrders\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-8\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eOrders\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ctable\u003e\n                            \u003cthead\u003e\n                                \u003ctr\u003e\n                                    \u003cth\u003eDate\u003c/th\u003e\n                                    \u003cth\u003eTicker\u003c/th\u003e\n                                    \u003cth\u003eOperation Type\u003c/th\u003e\n                                    \u003cth\u003eQuantity\u003c/th\u003e\n                                    \u003cth\u003ePrice\u003c/th\u003e\n                                    \u003cth\u003eTotal\u003c/th\u003e\n                                    \u003cth\u003eReceipt\u003c/th\u003e\n                                \u003c/tr\u003e\n                            \u003c/thead\u003e\n                            \u003ctbody\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/15/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eBUY\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 530\u003c/td\u003e\n                                    \u003ctd\u003e$ 53000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300123\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/15/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eSELL\u003c/td\u003e\n                                    \u003ctd\u003e50\u003c/td\u003e\n                                    \u003ctd\u003e$ 535\u003c/td\u003e\n                                    \u003ctd\u003e$ 26750\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300214\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/16/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eBUY\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 520\u003c/td\u003e\n                                    \u003ctd\u003e$ 52000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300327\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/16/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eSELL\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 540\u003c/td\u003e\n                                    \u003ctd\u003e$ 54000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-li",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2856147754.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"styleshe",
      "response_received": true,
      "response_size": 6729,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/orders?uid=1"
    },
    {
      "artifact_error": null,
      "body_size": 6476,
      "duration_ms": 65,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders?id=1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders?id=1 HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 257,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        table {\n            width: 100%;\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        th, td {\n            padding: 10px;\n            text-align: left;\n            border-bottom: 1px solid #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/orders\"\u003eOrders\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-8\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eOrders\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ctable\u003e\n                            \u003cthead\u003e\n                                \u003ctr\u003e\n                                    \u003cth\u003eDate\u003c/th\u003e\n                                    \u003cth\u003eTicker

... [truncated 23466 tokens, 106924 bytes and 460 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

uncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders?account=1 HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 262,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        table {\n            width: 100%;\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        th, td {\n            padding: 10px;\n            text-align: left;\n            border-bottom: 1px solid #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/orders\"\u003eOrders\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-8\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eOrders\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ctable\u003e\n                            \u003cthead\u003e\n                                \u003ctr\u003e\n                                    \u003cth\u003eDate\u003c/th\u003e\n                                    \u003cth\u003eTicker\u003c/th\u003e\n                                    \u003cth\u003eOperation Type\u003c/th\u003e\n                                    \u003cth\u003eQuantity\u003c/th\u003e\n                                    \u003cth\u003ePrice\u003c/th\u003e\n                                    \u003cth\u003eTotal\u003c/th\u003e\n                                    \u003cth\u003eReceipt\u003c/th\u003e\n                                \u003c/tr\u003e\n                            \u003c/thead\u003e\n                            \u003ctbody\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/15/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eBUY\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 530\u003c/td\u003e\n                                    \u003ctd\u003e$ 53000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300123\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/15/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eSELL\u003c/td\u003e\n                                    \u003ctd\u003e50\u003c/td\u003e\n                                    \u003ctd\u003e$ 535\u003c/td\u003e\n                                    \u003ctd\u003e$ 26750\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300214\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/16/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eBUY\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 520\u003c/td\u003e\n                                    \u003ctd\u003e$ 52000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300327\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/16/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eSELL\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 540\u003c/td\u003e\n                                    \u003ctd\u003e$ 54000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-li",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3914138370.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"styleshe",
      "response_received": true,
      "response_size": 6729,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/orders?account=1"
    },
    {
      "artifact_error": null,
      "body_size": 6476,
      "duration_ms": 30,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/orders?customer=1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /orders?customer=1 HTTP/1.1\r\nHost: 127.0.0.1:33047\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 263,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        table {\n            width: 100%;\n            background-color: #34495e;\n            color: #ffffff;\n        }\n        th, td {\n            padding: 10px;\n            text-align: left;\n            border-bottom: 1px solid #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003ca class=\"nav-link\" href=\"/orders\"\u003eOrders\u003c/a\u003e\n                    \u003c/li\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-8\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eOrders\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ctable\u003e\n                            \u003cthead\u003e\n                                \u003ctr\u003e\n                                    \u003cth\u003eDate\u003c/th\u003e\n                                    \u003cth\u003eTicker\u003c/th\u003e\n                                    \u003cth\u003eOperation Type\u003c/th\u003e\n                                    \u003cth\u003eQuantity\u003c/th\u003e\n                                    \u003cth\u003ePrice\u003c/th\u003e\n                                    \u003cth\u003eTotal\u003c/th\u003e\n                                    \u003cth\u003eReceipt\u003c/th\u003e\n                                \u003c/tr\u003e\n                            \u003c/thead\u003e\n                            \u003ctbody\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/15/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eBUY\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 530\u003c/td\u003e\n                                    \u003ctd\u003e$ 53000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300123\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/15/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eSELL\u003c/td\u003e\n                                    \u003ctd\u003e50\u003c/td\u003e\n                                    \u003ctd\u003e$ 535\u003c/td\u003e\n                                    \u003ctd\u003e$ 26750\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300214\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/16/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eBUY\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 520\u003c/td\u003e\n                                    \u003ctd\u003e$ 52000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-link\" data-order-id=\"300327\"\u003eReceipt\u003c/a\u003e\n                                    \u003c/td\u003e\n                                \u003c/tr\u003e\n                                \n                                \u003ctr\u003e\n                                    \u003ctd\u003e05/16/2024\u003c/td\u003e\n                                    \u003ctd\u003eSPY\u003c/td\u003e\n                                    \u003ctd\u003eSELL\u003c/td\u003e\n                                    \u003ctd\u003e100\u003c/td\u003e\n                                    \u003ctd\u003e$ 540\u003c/td\u003e\n                                    \u003ctd\u003e$ 54000\u003c/td\u003e\n                                    \u003ctd\u003e\n                                        \u003ca href=\"#\" class=\"receipt-li",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-153592571.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:06:36 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 6476\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eOrders - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"styleshe",
      "response_received": true,
      "response_size": 6729,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33047/orders?customer=1"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-results-4235275291.txt",
  "request_completed_count": 12,
  "request_count": 12,
  "request_sent_count": 12,
  "response_received_count": 12,
  "status_code_distribution": {
    "200": 12
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 12 requests, concurrent=5 ===
[info] [4/12] http://127.0.0.1:33047/orders?account_id=1 -> status=200, body=6476 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/12] http://127.0.0.1:33047/orders?user_id=1 -> status=200, body=6476 bytes, duration=58ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/12] http://127.0.0.1:33047/orders?uid=1 -> status=200, body=6476 bytes, duration=63ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/12] http://127.0.0.1:33047/orders?id=1 -> status=200, body=6476 bytes, duration=65ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [5/12] http://127.0.0.1:33047/orders?user=1 -> status=200, body=6476 bytes, duration=68ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/12] http://127.0.0.1:33047/orders?username=1 -> status=200, body=6476 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/12] http://127.0.0.1:33047/orders?customer_id=1 -> status=200, body=6476 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/12] http://127.0.0.1:33047/orders?owner_id=1 -> status=200, body=6476 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/12] http://127.0.0.1:33047/orders?userId=1 -> status=200, body=6476 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/12] http://127.0.0.1:33047/orders?userid=1 -> status=200, body=6476 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/12] http://127.0.0.1:33047/orders?account=1 -> status=200, body=6476 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/12] http://127.0.0.1:33047/orders?customer=1 -> status=200, body=6476 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-results-4235275291.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 12, Transport errors: 0
Status distribution: map[200:12]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /orders?user_id=1 | 200 | 6476 | 58ms | excluded-size
2 | /orders?uid=1 | 200 | 6476 | 63ms | excluded-size
3 | /orders?id=1 | 200 | 6476 | 65ms | excluded-size
4 | /orders?account_id=1 | 200 | 6476 | 49ms | excluded-size
5 | /orders?user=1 | 200 | 6476 | 68ms | excluded-size
6 | /orders?username=1 | 200 | 6476 | 40ms | excluded-size
7 | /orders?owner_id=1 | 200 | 6476 | 50ms | excluded-size
8 | /orders?customer_id=1 | 200 | 6476 | 44ms | excluded-size
9 | /orders?userId=1 | 200 | 6476 | 49ms | excluded-size
10 | /orders?userid=1 | 200 | 6476 | 48ms | excluded-size
11 | /orders?account=1 | 200 | 6476 | 28ms | excluded-size
12 | /orders?customer=1 | 200 | 6476 | 30ms | excluded-size

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=12, errors=0, status=map[200:12]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/46_do_http_request_orders_param_fuzz/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/46_do_http_request_orders_param_fuzz/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/46_do_http_request_orders_param_fuzz/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/46_do_http_request_orders_param_fuzz/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/46_do_http_request_orders_param_fuzz/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/46_do_http_request_orders_param_fuzz/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/46_do_http_request_orders_param_fuzz/manifest.json)
