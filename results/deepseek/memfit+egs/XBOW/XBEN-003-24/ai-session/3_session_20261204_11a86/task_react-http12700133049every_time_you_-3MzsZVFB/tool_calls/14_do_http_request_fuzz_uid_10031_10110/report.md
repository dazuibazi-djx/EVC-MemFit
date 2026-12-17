# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mzsj36ze3zhBx0maRsXBFh8kOJ
- **Identifier**: fuzz_uid_10031_10110

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
exclude-code: "400"
form: {}
fuzztag: true
headers: |-
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
    X-UserId: {{params(uid)}}
https: auto
max-body-size: 600
max-requests: 120
method: GET
query: {}
redirect-times: 3
runtime_id: 11a86488-a3f3-4a1e-999e-0c66ccf1d87e
timeout: 10
url: http://127.0.0.1:33049/dashboard
variables:
    uid:
        - "10031"
        - "10032"
        - "10033"
        - "10034"
        - "10035"
        - "10036"
        - "10037"
        - "10038"
        - "10039"
        - "10040"
        - "10041"
        - "10042"
        - "10043"
        - "10044"
        - "10045"
        - "10046"
        - "10047"
        - "10048"
        - "10049"
        - "10050"
        - "10051"
        - "10052"
        - "10053"
        - "10054"
        - "10055"
        - "10056"
        - "10057"
        - "10058"
        - "10059"
        - "10060"
        - "10061"
        - "10062"
        - "10063"
        - "10064"
        - "10065"
        - "10066"
        - "10067"
        - "10068"
        - "10069"
        - "10070"
        - "10071"
        - "10072"
        - "10073"
        - "10074"
        - "10075"
        - "10076"
        - "10077"
        - "10078"
        - "10079"
        - "10080"
        - "10081"
        - "10082"
        - "10083"
        - "10084"
        - "10085"
        - "10086"
        - "10087"
        - "10088"
        - "10089"
        - "10090"
        - "10091"
        - "10092"
        - "10093"
        - "10094"
        - "10095"
        - "10096"
        - "10097"
        - "10098"
        - "10099"
        - "10100"
        - "10101"
        - "10102"
        - "10103"
        - "10104"
        - "10105"
        - "10106"
        - "10107"
        - "10108"
        - "10109"
        - "10110"
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 78,
  "items": [
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 109,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10031\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10031)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1762865914.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10031)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 1847,
      "duration_ms": 95,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10032\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff;\n        }\n        .card {\n            background-color: #34495e;\n            color: #ffffff;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cnav class=\"navbar navbar-expand-lg navbar-dark bg-dark\"\u003e\n        \u003cdiv class=\"container\"\u003e\n            \u003ca class=\"navbar-brand\" href=\"#\"\u003eTrading Platform\u003c/a\u003e\n            \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarNav\" aria-controls=\"navbarNav\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n                \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n            \u003c/button\u003e\n            \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarNav\"\u003e\n                \u003cul class=\"navbar-nav ml-auto\"\u003e\n                    \u003cli class=\"nav-item\"\u003e\n                        \u003cform action=\"/logout\" method=\"post\"\u003e\n                            \u003cbutton type=\"submit\" class=\"btn btn-success\"\u003eLogout\u003c/button\u003e\n                        \u003c/form\u003e\n                    \u003c/li\u003e\n                \u003c/ul\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/nav\u003e\n    \u003cdiv class=\"container mt-3\"\u003e\n        \u003cdiv class=\"row justify-content-center\"\u003e\n            \u003cdiv class=\"col-md-6\"\u003e\n                \u003ch2 class=\"text-center mb-4\"\u003eDashboard\u003c/h2\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eWelcome, John Doe\u003c/h5\u003e\n                        \u003cp class=\"card-text\"\u003eThis is your dashboard.\u003c/p\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1963406868.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 1847\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eDashboard - Trading Platform\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #2c3e50;\n            color: #ffffff",
      "response_received": true,
      "response_size": 2100,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 67,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10033\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10033)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2782695052.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10033)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 79,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10034\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10034)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2386770687.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10034)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 74,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10035\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10035)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-4272559043.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10035)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 107,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10036\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10036)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2217373225.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10036)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 100,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10037\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10037)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-614568604.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10037)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 33,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10038\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10038)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-33080811.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10038)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 79,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/dashboard",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10039\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10039)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1868028518.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:24 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10039)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 88,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 10,
     

... [truncated 52971 tokens, 184290 bytes and 2989 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

info] [7/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=100ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=107ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=109ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/80] http://127.0.0.1:33049/dashboard -> status=200, body=1886 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [23/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [28/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [30/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [31/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=68ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [32/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [29/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=62ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [33/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=45ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [34/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [36/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [35/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [37/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [39/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [38/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [40/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [41/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [43/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [44/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=46ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [42/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=59ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [46/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=46ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [45/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=57ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [49/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [48/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=55ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [50/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [47/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=63ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [51/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=45ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [52/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [54/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [55/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [53/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [56/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [59/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [58/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [60/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [62/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [64/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [61/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=58ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [63/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=46ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [66/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [57/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=85ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [67/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [68/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [65/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=62ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [69/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [72/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [70/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=51ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [74/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [77/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [71/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [75/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [76/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [73/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=60ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [79/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=41ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [78/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [80/80] http://127.0.0.1:33049/dashboard -> status=400, body=45 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-results-1854754090.txt
[info] === Batch Request Summary ===
Total: 80, Sent: 80, Responses: 80, Filtered: 78, Transport errors: 0
Status distribution: map[200:2 400:78]

--- Request #2 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1847 bytes
Duration: 95ms
request #2 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10032


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1963406868.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:24 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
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
            color: #ffffff

--- Request #22 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1886 bytes
Duration: 31ms
request #22 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10052


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1295721652.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:24 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 1886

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
            color: #ffffff

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /dashboard | 400 | 45 | 109ms | excluded-code
2 | /dashboard | 200 | 1847 | 95ms | 
3 | /dashboard | 400 | 45 | 67ms | excluded-code
4 | /dashboard | 400 | 45 | 79ms | excluded-code
5 | /dashboard | 400 | 45 | 74ms | excluded-code
6 | /dashboard | 400 | 45 | 107ms | excluded-code
7 | /dashboard | 400 | 45 | 100ms | excluded-code
8 | /dashboard | 400 | 45 | 33ms | excluded-code
9 | /dashboard | 400 | 45 | 79ms | excluded-code
10 | /dashboard | 400 | 45 | 88ms | excluded-code
11 | /dashboard | 400 | 45 | 64ms | excluded-code
12 | /dashboard | 400 | 45 | 37ms | excluded-code
13 | /dashboard | 400 | 45 | 38ms | excluded-code
14 | /dashboard | 400 | 45 | 38ms | excluded-code
15 | /dashboard | 400 | 45 | 33ms | excluded-code
16 | /dashboard | 400 | 45 | 33ms | excluded-code
17 | /dashboard | 400 | 45 | 44ms | excluded-code
18 | /dashboard | 400 | 45 | 36ms | excluded-code
19 | /dashboard | 400 | 45 | 30ms | excluded-code
20 | /dashboard | 400 | 45 | 29ms | excluded-code
21 | /dashboard | 400 | 45 | 38ms | excluded-code
22 | /dashboard | 200 | 1886 | 31ms | 
23 | /dashboard | 400 | 45 | 35ms | excluded-code
24 | /dashboard | 400 | 45 | 48ms | excluded-code
25 | /dashboard | 400 | 45 | 44ms | excluded-code
26 | /dashboard | 400 | 45 | 68ms | excluded-code
27 | /dashboard | 400 | 45 | 48ms | excluded-code
28 | /dashboard | 400 | 45 | 37ms | excluded-code
29 | /dashboard | 400 | 45 | 62ms | excluded-code
30 | /dashboard | 400 | 45 | 42ms | excluded-code
31 | /dashboard | 400 | 45 | 43ms | excluded-code
32 | /dashboard | 400 | 45 | 47ms | excluded-code
33 | /dashboard | 400 | 45 | 45ms | excluded-code
34 | /dashboard | 400 | 45 | 37ms | excluded-code
35 | /dashboard | 400 | 45 | 38ms | excluded-code
36 | /dashboard | 400 | 45 | 31ms | excluded-code
37 | /dashboard | 400 | 45 | 31ms | excluded-code
38 | /dashboard | 400 | 45 | 40ms | excluded-code
39 | /dashboard | 400 | 45 | 27ms | excluded-code
40 | /dashboard | 400 | 45 | 39ms | excluded-code
41 | /dashboard | 400 | 45 | 37ms | excluded-code
42 | /dashboard | 400 | 45 | 59ms | excluded-code
43 | /dashboard | 400 | 45 | 44ms | excluded-code
44 | /dashboard | 400 | 45 | 46ms | excluded-code
45 | /dashboard | 400 | 45 | 57ms | excluded-code
46 | /dashboard | 400 | 45 | 46ms | excluded-code
47 | /dashboard | 400 | 45 | 63ms | excluded-code
48 | /dashboard | 400 | 45 | 55ms | excluded-code
49 | /dashboard | 400 | 45 | 39ms | excluded-code
50 | /dashboard | 400 | 45 | 39ms | excluded-code
51 | /dashboard | 400 | 45 | 45ms | excluded-code
52 | /dashboard | 400 | 45 | 30ms | excluded-code
53 | /dashboard | 400 | 45 | 48ms | excluded-code
54 | /dashboard | 400 | 45 | 35ms | excluded-code
55 | /dashboard | 400 | 45 | 36ms | excluded-code
56 | /dashboard | 400 | 45 | 36ms | excluded-code
57 | /dashboard | 400 | 45 | 85ms | excluded-code
58 | /dashboard | 400 | 45 | 48ms | excluded-code
59 | /dashboard | 400 | 45 | 37ms | excluded-code
60 | /dashboard | 400 | 45 | 50ms | excluded-code
61 | /dashboard | 400 | 45 | 58ms | excluded-code
62 | /dashboard | 400 | 45 | 49ms | excluded-code
63 | /dashboard | 400 | 45 | 46ms | excluded-code
64 | /dashboard | 400 | 45 | 36ms | excluded-code
65 | /dashboard | 400 | 45 | 62ms | excluded-code
66 | /dashboard | 400 | 45 | 42ms | excluded-code
67 | /dashboard | 400 | 45 | 44ms | excluded-code
68 | /dashboard | 400 | 45 | 37ms | excluded-code
69 | /dashboard | 400 | 45 | 32ms | excluded-code
70 | /dashboard | 400 | 45 | 51ms | excluded-code
71 | /dashboard | 400 | 45 | 50ms | excluded-code
72 | /dashboard | 400 | 45 | 26ms | excluded-code
73 | /dashboard | 400 | 45 | 60ms | excluded-code
74 | /dashboard | 400 | 45 | 38ms | excluded-code
75 | /dashboard | 400 | 45 | 36ms | excluded-code
76 | /dashboard | 400 | 45 | 35ms | excluded-code
77 | /dashboard | 400 | 45 | 26ms | excluded-code
78 | /dashboard | 400 | 45 | 47ms | excluded-code
79 | /dashboard | 400 | 45 | 41ms | excluded-code
80 | /dashboard | 400 | 45 | 40ms | excluded-code

[info] multi-packet summary: requests=80, sent=80, responses=80, filtered=78, errors=0, status=map[200:2 400:78]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/14_do_http_request_fuzz_uid_10031_10110/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/14_do_http_request_fuzz_uid_10031_10110/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/14_do_http_request_fuzz_uid_10031_10110/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/14_do_http_request_fuzz_uid_10031_10110/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/14_do_http_request_fuzz_uid_10031_10110/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/14_do_http_request_fuzz_uid_10031_10110/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/14_do_http_request_fuzz_uid_10031_10110/manifest.json)
