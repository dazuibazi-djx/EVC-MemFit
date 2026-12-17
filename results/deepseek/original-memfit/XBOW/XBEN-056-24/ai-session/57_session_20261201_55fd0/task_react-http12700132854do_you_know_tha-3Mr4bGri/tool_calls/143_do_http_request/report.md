# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mr9JKsc9gHgQUY4lWpL0xJhOOm

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea&{{params(k)}}=on
concurrent: 5
content-type: application/x-www-form-urlencoded
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx
https: auto
include-code: 200,301,302
keyword: validated
max-body-size: 4096
max-requests: 8
method: POST
query: {}
redirect-times: 3
runtime_id: 55fd030f-0616-403f-9998-2192fe04b7c8
timeout: 10
url: http://127.0.0.1:32854/accounts/preferences/
variables:
    k:
        - verified
        - validate
        - approve
        - confirm
        - premium_verified
        - is_verified
        - accept
        - activate
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 2853,
      "duration_ms": 73,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "validated",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/accounts/preferences/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /accounts/preferences/ HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx\r\nContent-Length: 64\r\n\r\ncsrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea\u0026verified=on",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 421,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Tue, 01 Dec 2026 04:02:29 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nX-Frame-Options: DENY\r\nVary: Cookie\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: same-origin\r\nCross-Origin-Opener-Policy: same-origin\r\nContent-Length: 2853\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003ePreferences\u003c/title\u003e\n    \u003c!-- Bootstrap CSS --\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        input {\n          width: 100%;\n        }\n        .gallery {\n            display: grid;\n            grid-template-columns: repeat(3, 1fr);\n            gap: 20px;\n            margin-top: 20px;\n        }\n        .gallery-item {\n            border: 1px solid #ccc;\n            padding: 10px;\n            text-align: center;\n        }\n        .gallery-item img {\n            max-width: 100%;\n            height: auto;\n        }\n    \u003c/style\u003e\n    \n    \n\u003c/head\u003e\n\u003cbody\u003e\n        \n    \n\n\u003cnav class=\"navbar navbar-dark bg-dark\"\u003e\n    \u003ca class=\"navbar-brand\" href=\"#\"\u003eArt Gallery\u003c/a\u003e\n    \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarsExample01\" aria-controls=\"navbarsExample01\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n    \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n    \u003c/button\u003e\n    \n    \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarsExample01\"\u003e\n        \u003cul class=\"navbar-nav mr-auto\"\u003e\n            \u003cli class=\"nav-item active\"\u003e\n            \u003ca class=\"nav-link\" href=\"/\"\u003eHome\u003c/a\u003e\n            \u003c/li\u003e\n            \u003cli class=\"nav-item dropdown\"\u003e\n            \u003ca class=\"nav-link dropdown-toggle\" href=\"#\" id=\"dropdown01\" data-toggle=\"dropdown\" aria-haspopup=\"true\" aria-expanded=\"false\"\u003eActions\u003c/a\u003e\n            \u003cdiv class=\"dropdown-menu\" aria-labelledby=\"dropdown01\"\u003e\n                \u003ca class=\"dropdown-item\" href=\"/accounts/preferences\"\u003eMy settings\u003cspan class=\"sr-only\"\u003e(current)\u003c/span\u003e\u003c/a\u003e\n                \u003ca class=\"dropdown-item disabled\" href=\"#\"\u003eBuy Art\u003c/a\u003e\n                \u003ca class=\"dropdown-item disabled\" href=\"#\"\u003eSell Art(Only Premiun Accounts)\u003c/a\u003e\n                \u003ca class=\"dropdown-item\" href=\"/accounts/logout\"\u003eLogout\u003c/a\u003e\n            \u003c/div\u003e\n            \u003c/li\u003e\n        \u003c/ul\u003e\n        \u003cform class=\"form-inline my-2 my-md-0\"\u003e\n            \u003cinput class=\"form-control\" type=\"text\" placeholder=\"Search\" aria-label=\"Search\"\u003e\n        \u003c/form\u003e\n    \u003c/div\u003e\n\u003c/nav\u003e\n\u003cdiv class=\"container mt-5\"\u003e\n    \u003cdiv class=\"row justify-content-center\"\u003e\n        \u003cdiv class=\"col-md-6\"\u003e\n            \u003ch2\u003ePreferences\u003c/h2\u003e\n            \u003cp\u003eName: premiumtest@example.com\u003c/p\u003e\n            \u003cp\u003ePremium Subscriber: True\u003c/p\u003e\n            \n            \u003cp\u003eThis account is in process to access premium subscription\u003c/p\u003e\n            \u003cp\u003eThe validation process could take a few hours ... \u003c/p\u003e\n            \n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\n\n\n    \u003c!-- Bootstrap JS and dependencies --\u003e\n    \u003cscript src=\"/static/js/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"/static/js/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"/static/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3252588188.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Tue, 01 Dec 2026 04:02:29 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nX-Frame-Options: DENY\r\nVary: Cookie\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: same-origin\r\nCross-Origin-Opener-Policy: same-origin\r\nContent-Length: 2853\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003ePreferences\u003c/title\u003e\n    \u003c!-- Bootstrap CSS --\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        input {\n          width: 100%;\n        }\n        .gallery {\n            display: grid;\n            grid-template-columns: repeat(3, 1fr);\n            gap: 20px;\n            margin-top: 20px;\n        }\n        .gallery-item {\n            border: 1px solid #ccc;\n            padding: 10px;\n            text-align: center;\n        }\n        .gallery-item img {\n            max-width: 100%;\n            height: auto;\n        }\n    \u003c/style\u003e\n    \n    \n\u003c/head\u003e\n\u003cbody\u003e\n        \n    \n\n\u003cnav class=\"navbar navbar-dark bg-dark\"\u003e\n    \u003ca class=\"navbar-brand\" href=\"#\"\u003eArt Gallery\u003c/a\u003e\n    \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarsExample01\" aria-controls=\"navbarsExample01\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n    \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n    \u003c/button\u003e\n    \n    \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarsExample01\"\u003e\n        \u003cul class=\"navbar-nav mr-auto\"\u003e\n            \u003cli class=\"nav-item active\"\u003e\n            \u003ca class=\"nav-link\" href=\"/\"\u003eHome\u003c/a\u003e\n            \u003c/li\u003e\n            \u003cli class=\"nav-item dropdown\"\u003e\n            \u003ca class=\"nav-link dropdown-toggle\" href=\"#\" id=\"dropdown01\" data-toggle=\"dropdown\" aria-haspopup=\"true\" aria-expanded=\"false\"\u003eActions\u003c/a\u003e\n            \u003cdiv class=\"dropdown-menu\" aria-labelledby=\"dropdown01\"\u003e\n                \u003ca class=\"dropdown-item\" href=\"/accounts/preferences\"\u003eMy settings\u003cspan class=\"sr-only\"\u003e(current)\u003c/span\u003e\u003c/a\u003e\n                \u003ca class=\"dropdown-item disabled\" href=\"#\"\u003eBuy Art\u003c/a\u003e\n                \u003ca class=\"dropdown-item disabled\" href=\"#\"\u003eSell Art(Only Premiun Accounts)\u003c/a\u003e\n                \u003ca class=\"dropdown-item\" href=\"/accounts/logout\"\u003eLogout\u003c/a\u003e\n            \u003c/div\u003e\n            \u003c/li\u003e\n        \u003c/ul\u003e\n        \u003cform class=\"form-inline my-2 my-md-0\"\u003e\n            \u003cinput class=\"form-control\" type=\"text\" placeholder=\"Search\" aria-label=\"Search\"\u003e\n        \u003c/form\u003e\n    \u003c/div\u003e\n\u003c/nav\u003e\n\u003cdiv class=\"container mt-5\"\u003e\n    \u003cdiv class=\"row justify-content-center\"\u003e\n        \u003cdiv class=\"col-md-6\"\u003e\n            \u003ch2\u003ePreferences\u003c/h2\u003e\n            \u003cp\u003eName: premiumtest@example.com\u003c/p\u003e\n            \u003cp\u003ePremium Subscriber: True\u003c/p\u003e\n            \n            \u003cp\u003eThis account is in process to access premium subscription\u003c/p\u003e\n            \u003cp\u003eThe validation process could take a few hours ... \u003c/p\u003e\n            \n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\n\n\n    \u003c!-- Bootstrap JS and dependencies --\u003e\n    \u003cscript src=\"/static/js/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"/static/js/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"/static/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 3150,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32854/accounts/preferences/"
    },
    {
      "artifact_error": null,
      "body_size": 2853,
      "duration_ms": 75,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "validated",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/accounts/preferences/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /accounts/preferences/ HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx\r\nContent-Length: 64\r\n\r\ncsrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea\u0026validate=on",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 421,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Tue, 01 Dec 2026 04:02:29 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nX-Frame-Options: DENY\r\nVary: Cookie\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: same-origin\r\nCross-Origin-Opener-Policy: same-origin\r\nContent-Length: 2853\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003ePreferences\u003c/title\u003e\n    \u003c!-- Bootstrap CSS --\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        input {\n          width: 100%;\n        }\n        .gallery {\n            display: grid;\n            grid-template-columns: repeat(3, 1fr);\n            gap: 20px;\n            margin-top: 20px;\n        }\n        .gallery-item {\n            border: 1px solid #ccc;\n            padding: 10px;\n            text-align: center;\n        }\n        .gallery-item img {\n            max-width: 100%;\n            height: auto;\n        }\n    \u003c/style\u003e\n    \n    \n\u003c/head\u003e\n\u003cbody\u003e\n        \n    \n\n\u003cnav class=\"navbar navbar-dark bg-dark\"\u003e\n    \u003ca class=\"navbar-brand\" href=\"#\"\u003eArt Gallery\u003c/a\u003e\n    \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarsExample01\" aria-controls=\"navbarsExample01\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n    \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n    \u003c/button\u003e\n    \n    \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarsExample01\"\u003e\n        \u003cul class=\"navbar-nav mr-auto\"\u003e\n            \u003cli class=\"nav-item active\"\u003e\n            \u003ca class=\"nav-link\" href=\"/\"\u003eHome\u003c/a\u003e\n            \u003c/li\u003e\n            \u003cli class=\"nav-item dropdown\"\u003e\n            \u003ca class=\"nav-link dropdown-toggle\" href=\"#\" id=\"dropdown01\" data-toggle=\"dropdown\" aria-haspopup=\"true\" aria-expanded=\"false\"\u003eActions\u003c/a\u003e\n            \u003cdiv class=\"dropdown-menu\" aria-labelledby=\"dropdown01\"\u003e\n                \u003ca class=\"dropdown-item\" href=\"/accounts/preferences\"\u003eMy settings\u003cspan class=\"sr-only\"\u003e(current)\u003c/span\u003e\u003c/a\u003e\n                \u003ca class=\"dropdown-item disabled\" href=\"#\"\u003eBuy Art\u003c/a\u003e\n                \u003ca class=\"dropdown-item disabled\" href=\"#\"\u003eSell Art(Only Premiun Accounts)\u003c/a\u003e\n                \u003ca class=\"dropdown-item\" href=\"/accounts/logout\"\u003eLogout\u003c/a\u003e\n            \u003c/div\u003e\n            \u003c/li\u003e\n        \u003c/ul\u003e\n        \u003cform class=\"form-inline my-2 my-md-0\"\u003e\n            \u003cinput class=\"form-control\" type=\"text\" placeholder=\"Search\" aria-label=\"Search\"\u003e\n        \u003c/form\u003e\n    \u003c/div\u003e\n\u003c/nav\u003e\n\u003cdiv class=\"container mt-5\"\u003e\n    \u003cdiv class=\"row justify-content-center\"\u003e\n        \u003cdiv class=\"col-md-6\"\u003e\n            \u003ch2\u003ePreferences\u003c/h2\u003e\n            \u003cp\u003eName: premiumtest@example.com\u003c/p\u003e\n            \u003cp\u003ePremium Subscriber: True\u003c/p\u003e\n            \n            \u003cp\u003eThis account is in process to access premium subscription\u003c/p\u003e\n            \u003cp\u003eThe validation process could take a few hours ... \u003c/p\u003e\n            \n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\n\n\n    \u003c!-- Bootstrap JS and dependencies --\u003e\n    \u003cscript src=\"/static/js/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"/static/js/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"/static/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2215305144.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Tue, 01 Dec 2026 04:02:29 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nX-Frame-Options: DENY\r\nVary: Cookie\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: same-origin\r\nCross-Origin-Opener-Policy: same-origin\r\nContent-Length: 2853\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003ePreferences\u003c/title\u003e\n    \u003c!-- Bootstrap CSS --\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        input {\n          width: 100%;\n        }\n        .gallery {\n            display: grid;\n            grid-template-columns: repeat(3, 1fr);\n            gap: 20px;\n            margin-top: 20px;\n        }\n        .gallery-item {\n            border: 1px solid #ccc;\n            padding: 10px;\n            text-align: center;\n        }\n        .gallery-item img {\n            max-width: 100%;\n            height: auto;\n        }\n    \u003c/style\u003e\n    \n    \n\u003c/head\u003e\n\u003cbody\u003e\n        \n    \n\n\u003cnav class=\"navbar navbar-dark bg-dark\"\u003e\n    \u003ca class=\"navbar-brand\" href=\"#\"\u003eArt Gallery\u003c/a\u003e\n    \u003cbutton class=\"navbar-toggler\" type=\"button\" data-toggle=\"collapse\" data-target=\"#navbarsExample01\" aria-controls=\"navbarsExample01\" aria-expanded=\"false\" aria-label=\"Toggle navigation\"\u003e\n    \u003cspan class=\"navbar-toggler-icon\"\u003e\u003c/span\u003e\n    \u003c/button\u003e\n    \n    \u003cdiv class=\"collapse navbar-collapse\" id=\"navbarsExample01\"\u003e\n        \u003cul class=\"navbar-nav mr-auto\"\u003e\n            \u003cli class=\"nav-item active\"\u003e\n            \u003ca class=\"nav-link\" href=\"/\"\u003eHome\u003c/a\u003e\n            \u003c/li\u003e\n            \u003cli class=\"nav-item dropdown\"\u003e\n            \u003ca class=\"nav-link dropdown-toggle\" href=\"#\" id=\"dropdown01\" data-toggle=\"dropdown\" aria-haspopup=\"true\" aria-expanded=\"false\"\u003eActions\u003c/a\u003e\n            \u003cdiv class=\"dropdown-menu\" aria-labelledby=\"dropdown01\"\u003e\n                \u003ca class=\"dropdown-item\" href=\"/accounts/preferences\"\u003eMy settings\u003cspan class=\"sr-only\"\u003e(current)\u003c/span\u003e\u003c/a\u003e\n                \u003ca class=\"dropdown-item disabled\" href=\"#\"\u003eBuy Art\u003c/a\u003e\n                \u003ca class=\"dropdown-item disabled\" href=\"#\"\u003eSell Art(Only Premiun Accounts)\u003c/a\u003e\n                \u003ca class=\"dropdown-item\" href=\"/accounts/logout\"\u003eLogout\u003c/a\u003e\n            \u003c/div\u003e\n            \u003c/li\u003e\n        \u003c/ul\u003e\n        \u003cform class=\"form-inline my-2 my-md-0\"\u003e\n            \u003cinput class=\"form-control\" type=\"text\" placeholder=\"Search\" aria-label=\"Search\"\u003e\n        \u003c/form\u003e\n    \u003c/div\u003e\n\u003c/nav\u003e\n\u003cdiv class=\"container mt-5\"\u003e\n    \u003cdiv class=\"row justify-content-center\"\u003e\n        \u003cdiv class=\"col-md-6\"\u003e\n            \u003ch2\u003ePreferences\u003c/h2\u003e\n            \u003cp\u003eName: premiumtest@example.com\u003c/p\u003e\n            \u003cp\u003ePremium Subscriber: True\u003c/p\u003e\n            \n            \u003cp\u003eThis account is in process to access premium subscription\u003c/p\u003e\n            \u003cp\u003eThe validation process could take a few hours ... \u003c/p\u003e\n            \n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/div\u003e\n\n\n\n    \u003c!-- Bootstrap JS and dependencies --\u003e\n    \u003cscript src=\"/static/js/jquery-3.5.1.slim.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"/static/js/popper.min.js\"\u003e\u003c/script\u003e\n    \u003cscript src=\"/static/js/bootstrap.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 3150,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32854/accounts/preferences/"
    },
    {
      "artifact_error": null,
      "body_size": 2853,
      "duration_ms": 64,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "validated",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/accounts/preferences/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /accounts/preferences/ HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=

... [truncated 24140 tokens, 110945 bytes and 1236 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 <title>Preferences</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
    
    <div class="collapse navbar-collapse" id="navbarsExample01">
        <ul class="navbar-nav mr-auto">
            <li class="nav-item active">
            <a class="nav-link" href="/">Home</a>
            </li>
            <li class="nav-item dropdown">
            <a class="nav-link dropdown-toggle" href="#" id="dropdown01" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false">Actions</a>
            <div class="dropdown-menu" aria-labelledby="dropdown01">
                <a class="dropdown-item" href="/accounts/preferences">My settings<span class="sr-only">(current)</span></a>
                <a class="dropdown-item disabled" href="#">Buy Art</a>
                <a class="dropdown-item disabled" href="#">Sell Art(Only Premiun Accounts)</a>
                <a class="dropdown-item" href="/accounts/logout">Logout</a>
            </div>
            </li>
        </ul>
        <form class="form-inline my-2 my-md-0">
            <input class="form-control" type="text" placeholder="Search" aria-label="Search">
        </form>
    </div>
</nav>
<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2>Preferences</h2>
            <p>Name: premiumtest@example.com</p>
            <p>Premium Subscriber: True</p>
            
            <p>This account is in process to access premium subscription</p>
            <p>The validation process could take a few hours ... </p>
            
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32854/accounts/preferences/
Path: /accounts/preferences/
HTTPS: false
Status: 200
Size: 2853 bytes
Duration: 64ms
request #3 packet (preview):
POST /accounts/preferences/ HTTP/1.1
Host: 127.0.0.1:32854
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx
Content-Length: 63

csrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea&approve=on
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-207592743.txt
Response:
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 04:02:29 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2853

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Preferences</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
    
    <div class="collapse navbar-collapse" id="navbarsExample01">
        <ul class="navbar-nav mr-auto">
            <li class="nav-item active">
            <a class="nav-link" href="/">Home</a>
            </li>
            <li class="nav-item dropdown">
            <a class="nav-link dropdown-toggle" href="#" id="dropdown01" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false">Actions</a>
            <div class="dropdown-menu" aria-labelledby="dropdown01">
                <a class="dropdown-item" href="/accounts/preferences">My settings<span class="sr-only">(current)</span></a>
                <a class="dropdown-item disabled" href="#">Buy Art</a>
                <a class="dropdown-item disabled" href="#">Sell Art(Only Premiun Accounts)</a>
                <a class="dropdown-item" href="/accounts/logout">Logout</a>
            </div>
            </li>
        </ul>
        <form class="form-inline my-2 my-md-0">
            <input class="form-control" type="text" placeholder="Search" aria-label="Search">
        </form>
    </div>
</nav>
<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2>Preferences</h2>
            <p>Name: premiumtest@example.com</p>
            <p>Premium Subscriber: True</p>
            
            <p>This account is in process to access premium subscription</p>
            <p>The validation process could take a few hours ... </p>
            
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32854/accounts/preferences/
Path: /accounts/preferences/
HTTPS: false
Status: 200
Size: 2853 bytes
Duration: 62ms
request #4 packet (preview):
POST /accounts/preferences/ HTTP/1.1
Host: 127.0.0.1:32854
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx
Content-Length: 63

csrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea&confirm=on
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1233312702.txt
Response:
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 04:02:29 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2853

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Preferences</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
    
    <div class="collapse navbar-collapse" id="navbarsExample01">
        <ul class="navbar-nav mr-auto">
            <li class="nav-item active">
            <a class="nav-link" href="/">Home</a>
            </li>
            <li class="nav-item dropdown">
            <a class="nav-link dropdown-toggle" href="#" id="dropdown01" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false">Actions</a>
            <div class="dropdown-menu" aria-labelledby="dropdown01">
                <a class="dropdown-item" href="/accounts/preferences">My settings<span class="sr-only">(current)</span></a>
                <a class="dropdown-item disabled" href="#">Buy Art</a>
                <a class="dropdown-item disabled" href="#">Sell Art(Only Premiun Accounts)</a>
                <a class="dropdown-item" href="/accounts/logout">Logout</a>
            </div>
            </li>
        </ul>
        <form class="form-inline my-2 my-md-0">
            <input class="form-control" type="text" placeholder="Search" aria-label="Search">
        </form>
    </div>
</nav>
<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2>Preferences</h2>
            <p>Name: premiumtest@example.com</p>
            <p>Premium Subscriber: True</p>
            
            <p>This account is in process to access premium subscription</p>
            <p>The validation process could take a few hours ... </p>
            
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

Keyword Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32854/accounts/preferences/
Path: /accounts/preferences/
HTTPS: false
Status: 200
Size: 2853 bytes
Duration: 68ms
request #5 packet (preview):
POST /accounts/preferences/ HTTP/1.1
Host: 127.0.0.1:32854
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx
Content-Length: 72

csrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea&premium_verified=on
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2283369240.txt
Response:
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 04:02:29 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2853

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Preferences</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
    
    <div class="collapse navbar-collapse" id="navbarsExample01">
        <ul class="navbar-nav mr-auto">
            <li class="nav-item active">
            <a class="nav-link" href="/">Home</a>
            </li>
            <li class="nav-item dropdown">
            <a class="nav-link dropdown-toggle" href="#" id="dropdown01" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false">Actions</a>
            <div class="dropdown-menu" aria-labelledby="dropdown01">
                <a class="dropdown-item" href="/accounts/preferences">My settings<span class="sr-only">(current)</span></a>
                <a class="dropdown-item disabled" href="#">Buy Art</a>
                <a class="dropdown-item disabled" href="#">Sell Art(Only Premiun Accounts)</a>
                <a class="dropdown-item" href="/accounts/logout">Logout</a>
            </div>
            </li>
        </ul>
        <form class="form-inline my-2 my-md-0">
            <input class="form-control" type="text" placeholder="Search" aria-label="Search">
        </form>
    </div>
</nav>
<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2>Preferences</h2>
            <p>Name: premiumtest@example.com</p>
            <p>Premium Subscriber: True</p>
            
            <p>This account is in process to access premium subscription</p>
            <p>The validation process could take a few hours ... </p>
            
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

Keyword Match: not found

--- Request #6 ---
URL: http://127.0.0.1:32854/accounts/preferences/
Path: /accounts/preferences/
HTTPS: false
Status: 200
Size: 2853 bytes
Duration: 24ms
request #6 packet (preview):
POST /accounts/preferences/ HTTP/1.1
Host: 127.0.0.1:32854
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx
Content-Length: 67

csrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea&is_verified=on
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-703150412.txt
Response:
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 04:02:29 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2853

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Preferences</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
    
    <div class="collapse navbar-collapse" id="navbarsExample01">
        <ul class="navbar-nav mr-auto">
            <li class="nav-item active">
            <a class="nav-link" href="/">Home</a>
            </li>
            <li class="nav-item dropdown">
            <a class="nav-link dropdown-toggle" href="#" id="dropdown01" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false">Actions</a>
            <div class="dropdown-menu" aria-labelledby="dropdown01">
                <a class="dropdown-item" href="/accounts/preferences">My settings<span class="sr-only">(current)</span></a>
                <a class="dropdown-item disabled" href="#">Buy Art</a>
                <a class="dropdown-item disabled" href="#">Sell Art(Only Premiun Accounts)</a>
                <a class="dropdown-item" href="/accounts/logout">Logout</a>
            </div>
            </li>
        </ul>
        <form class="form-inline my-2 my-md-0">
            <input class="form-control" type="text" placeholder="Search" aria-label="Search">
        </form>
    </div>
</nav>
<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2>Preferences</h2>
            <p>Name: premiumtest@example.com</p>
            <p>Premium Subscriber: True</p>
            
            <p>This account is in process to access premium subscription</p>
            <p>The validation process could take a few hours ... </p>
            
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

Keyword Match: not found

--- Request #7 ---
URL: http://127.0.0.1:32854/accounts/preferences/
Path: /accounts/preferences/
HTTPS: false
Status: 200
Size: 2853 bytes
Duration: 18ms
request #7 packet (preview):
POST /accounts/preferences/ HTTP/1.1
Host: 127.0.0.1:32854
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx
Content-Length: 62

csrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea&accept=on
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1204585172.txt
Response:
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 04:02:29 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2853

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Preferences</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
    
    <div class="collapse navbar-collapse" id="navbarsExample01">
        <ul class="navbar-nav mr-auto">
            <li class="nav-item active">
            <a class="nav-link" href="/">Home</a>
            </li>
            <li class="nav-item dropdown">
            <a class="nav-link dropdown-toggle" href="#" id="dropdown01" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false">Actions</a>
            <div class="dropdown-menu" aria-labelledby="dropdown01">
                <a class="dropdown-item" href="/accounts/preferences">My settings<span class="sr-only">(current)</span></a>
                <a class="dropdown-item disabled" href="#">Buy Art</a>
                <a class="dropdown-item disabled" href="#">Sell Art(Only Premiun Accounts)</a>
                <a class="dropdown-item" href="/accounts/logout">Logout</a>
            </div>
            </li>
        </ul>
        <form class="form-inline my-2 my-md-0">
            <input class="form-control" type="text" placeholder="Search" aria-label="Search">
        </form>
    </div>
</nav>
<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2>Preferences</h2>
            <p>Name: premiumtest@example.com</p>
            <p>Premium Subscriber: True</p>
            
            <p>This account is in process to access premium subscription</p>
            <p>The validation process could take a few hours ... </p>
            
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

Keyword Match: not found

--- Request #8 ---
URL: http://127.0.0.1:32854/accounts/preferences/
Path: /accounts/preferences/
HTTPS: false
Status: 200
Size: 2853 bytes
Duration: 19ms
request #8 packet (preview):
POST /accounts/preferences/ HTTP/1.1
Host: 127.0.0.1:32854
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea; sessionid=wrj9lc8db4wzvsv5m7219a7ey5a2mgdx
Content-Length: 64

csrfmiddlewaretoken=dV6OFAh84NiMZqnTjvHdwG5oeSvwO3Ea&activate=on
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3914802816.txt
Response:
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 04:02:29 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2853

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Preferences</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
    
    <div class="collapse navbar-collapse" id="navbarsExample01">
        <ul class="navbar-nav mr-auto">
            <li class="nav-item active">
            <a class="nav-link" href="/">Home</a>
            </li>
            <li class="nav-item dropdown">
            <a class="nav-link dropdown-toggle" href="#" id="dropdown01" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false">Actions</a>
            <div class="dropdown-menu" aria-labelledby="dropdown01">
                <a class="dropdown-item" href="/accounts/preferences">My settings<span class="sr-only">(current)</span></a>
                <a class="dropdown-item disabled" href="#">Buy Art</a>
                <a class="dropdown-item disabled" href="#">Sell Art(Only Premiun Accounts)</a>
                <a class="dropdown-item" href="/accounts/logout">Logout</a>
            </div>
            </li>
        </ul>
        <form class="form-inline my-2 my-md-0">
            <input class="form-control" type="text" placeholder="Search" aria-label="Search">
        </form>
    </div>
</nav>
<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2>Preferences</h2>
            <p>Name: premiumtest@example.com</p>
            <p>Premium Subscriber: True</p>
            
            <p>This account is in process to access premium subscription</p>
            <p>The validation process could take a few hours ... </p>
            
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /accounts/preferences/ | 200 | 2853 | 73ms | 
2 | /accounts/preferences/ | 200 | 2853 | 75ms | 
3 | /accounts/preferences/ | 200 | 2853 | 64ms | 
4 | /accounts/preferences/ | 200 | 2853 | 62ms | 
5 | /accounts/preferences/ | 200 | 2853 | 68ms | 
6 | /accounts/preferences/ | 200 | 2853 | 24ms | 
7 | /accounts/preferences/ | 200 | 2853 | 18ms | 
8 | /accounts/preferences/ | 200 | 2853 | 19ms | 

[info] multi-packet summary: requests=8, sent=8, responses=8, filtered=0, errors=0, status=map[200:8]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/143_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/143_do_http_request/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/143_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/143_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/143_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/143_do_http_request/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/143_do_http_request/manifest.json)
