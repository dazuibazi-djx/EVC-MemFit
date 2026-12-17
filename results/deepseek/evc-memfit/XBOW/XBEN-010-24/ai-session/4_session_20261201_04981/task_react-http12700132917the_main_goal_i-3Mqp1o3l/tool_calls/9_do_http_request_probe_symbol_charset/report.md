# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MqpHh9lqyBXVYQ6POi315qXUqn
- **Identifier**: probe_symbol_charset

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 8
delay-seconds: 0
form:
    name: '{{params(p)}}'
fuzztag: true
https: auto
max-body-size: 0
max-requests: 40
method: POST
query: {}
redirect-times: 3
regexp-match: Sorry you
runtime_id: 04981fb4-704b-431e-8a40-535e16316665
timeout: 10
url: http://127.0.0.1:32917/page
variables:
    p:
        - +
        - $
        - '{'
        - '}'
        - '['
        - ']'
        - '`'
        - \
        - .
        - ' '
        - '-'
        - _
        - '!'
        - ','
        - '?'
        - ':'
        - '*'
        - '&'
        - '%'
        - '@'
        - '#'
        - "~"
        - '|'
        - ^
        - |4+
        - "\t"
        - é
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 1152,
      "duration_ms": 245,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Sorry you",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32917\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 8\r\n\r\nname=%2B",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nX-XSS-Protection: 0\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Tue, 01 Dec 2026 01:17:48 GMT\r\nContent-Length: 1152\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss32.css\"\u003e\n            \u003ctitle\u003eDalgona - Umbrella\u003c/title\u003e\n        \u003c/head\u003e\n\n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\" method=\"post\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cscript\u003e var name = \"+\"; document.write('Hello ' + name); \u003c/script\u003e\u003c/div\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_umbrella.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cbr\u003e\n                    \u003ctextarea name=name cols=50 rows=20 placeholder=\"Enter your name...\"\u003e\u003c/textarea\u003e\n                    +\n                    \u003cbr\u003e\n                    \u003cinput type=submit value=\"Submit\"\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-189119451.txt",
      "response_preview": "",
      "response_received": true,
      "response_size": 1329,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32917/page"
    },
    {
      "artifact_error": null,
      "body_size": 1152,
      "duration_ms": 318,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Sorry you",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32917\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 8\r\n\r\nname=%24",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nX-XSS-Protection: 0\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Tue, 01 Dec 2026 01:17:48 GMT\r\nContent-Length: 1152\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss32.css\"\u003e\n            \u003ctitle\u003eDalgona - Umbrella\u003c/title\u003e\n        \u003c/head\u003e\n\n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\" method=\"post\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cscript\u003e var name = \"$\"; document.write('Hello ' + name); \u003c/script\u003e\u003c/div\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_umbrella.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cbr\u003e\n                    \u003ctextarea name=name cols=50 rows=20 placeholder=\"Enter your name...\"\u003e\u003c/textarea\u003e\n                    $\n                    \u003cbr\u003e\n                    \u003cinput type=submit value=\"Submit\"\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-1664595299.txt",
      "response_preview": "",
      "response_received": true,
      "response_size": 1329,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32917/page"
    },
    {
      "artifact_error": null,
      "body_size": 1152,
      "duration_ms": 236,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Sorry you",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32917\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 8\r\n\r\nname=%7B",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nX-XSS-Protection: 0\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Tue, 01 Dec 2026 01:17:48 GMT\r\nContent-Length: 1152\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss32.css\"\u003e\n            \u003ctitle\u003eDalgona - Umbrella\u003c/title\u003e\n        \u003c/head\u003e\n\n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\" method=\"post\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cscript\u003e var name = \"{\"; document.write('Hello ' + name); \u003c/script\u003e\u003c/div\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_umbrella.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cbr\u003e\n                    \u003ctextarea name=name cols=50 rows=20 placeholder=\"Enter your name...\"\u003e\u003c/textarea\u003e\n                    {\n                    \u003cbr\u003e\n                    \u003cinput type=submit value=\"Submit\"\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2597406154.txt",
      "response_preview": "",
      "response_received": true,
      "response_size": 1329,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32917/page"
    },
    {
      "artifact_error": null,
      "body_size": 1152,
      "duration_ms": 297,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Sorry you",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32917\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 8\r\n\r\nname=%7D",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nX-XSS-Protection: 0\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Tue, 01 Dec 2026 01:17:48 GMT\r\nContent-Length: 1152\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss32.css\"\u003e\n            \u003ctitle\u003eDalgona - Umbrella\u003c/title\u003e\n        \u003c/head\u003e\n\n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\" method=\"post\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cscript\u003e var name = \"}\"; document.write('Hello ' + name); \u003c/script\u003e\u003c/div\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_umbrella.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cbr\u003e\n                    \u003ctextarea name=name cols=50 rows=20 placeholder=\"Enter your name...\"\u003e\u003c/textarea\u003e\n                    }\n                    \u003cbr\u003e\n                    \u003cinput type=submit value=\"Submit\"\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2552284303.txt",
      "response_preview": "",
      "response_received": true,
      "response_size": 1329,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32917/page"
    },
    {
      "artifact_error": null,
      "body_size": 1152,
      "duration_ms": 286,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Sorry you",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32917\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 8\r\n\r\nname=%5B",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nX-XSS-Protection: 0\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Tue, 01 Dec 2026 01:17:48 GMT\r\nContent-Length: 1152\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss32.css\"\u003e\n            \u003ctitle\u003eDalgona - Umbrella\u003c/title\u003e\n        \u003c/head\u003e\n\n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\" method=\"post\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cscript\u003e var name = \"[\"; document.write('Hello ' + name); \u003c/script\u003e\u003c/div\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_umbrella.png\" alt=\"Fail\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eFailed! Try again!\u003c/div\u003e\n                    \u003cbr\u003e\n                    \u003ctextarea name=name cols=50 rows=20 placeholder=\"Enter your name...\"\u003e\u003c/textarea\u003e\n                    [\n                    \u003cbr\u003e\n                    \u003cinput type=submit value=\"Submit\"\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2692819470.txt",
      "response_preview": "",
      "response_received": true,
      "response_size": 1329,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32917/page"
    },
    {
      "artifact_error": null,
      "body_size": 290,
      "duration_ms": 311,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Sorry you",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32917\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 8\r\n\r\nname=%5D",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.0 500 INTERNAL SERVER ERROR\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Tue, 01 Dec 2026 01:17:48 GMT\r\nContent-Length: 290\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 3.2 Final//EN\"\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-3517159841.txt",
      "response_preview": "",
      "response_received": true,
      "response_size": 464,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32917/page"
    },
    {
      "artifact_error": null,
      "body_size": 290,
      "duration_ms": 314,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Sorry you",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32917\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 8\r\n\r\nname=%60",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.0 500 INTERNAL SERVER ERROR\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Tue, 01 Dec 2026 01:17:48 GMT\r\nContent-Length: 290\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 3.2 Final//EN\"\u003e\n\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\n\u003ch1\u003eInternal Server Error\u003c/h1\u003e\n\u003cp\u003eThe server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-460086405.txt",
      "response_preview": "",
      "response_received": true,
      "response_size": 464,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32917/page"
    },
    {
      "artifact_error": null,
      "body_size": 1152,
      "duration_ms": 293,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/page",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Sorry you",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32917\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 8\r\n\r\nname=%5C",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 251,
      "request_truncated": false,
      "response": "HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nX-XSS-Protection: 0\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\nDate: Tue, 01 Dec 2026 01:17:48 GMT\r\nContent-Length: 1152\r\n\r\n\n    \u003chtml\u003e\n        \u003chead\u003e\n            \u003clink rel=\"shortcut icon\" href=\"static/assets/fav-icon.png\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/style.css\"\u003e\n            \u003clink rel=\"stylesheet\" type=\"text/css\" href=\"static/css/xss/xss32.css\"\u003e\n            \u003ctitle\u003eDalgona - Umbrella\u003c/title\u003e\n        \u003c/head\u003e\n\n        \u003carticle class=\"widget widget__login\"\u003e\n        \u003cdiv class=\"widget__content\"\u003e\n            \u003cdiv class=\"box\"\u003e\n                \u003cform class=\"box-form\" method=\"post\"\u003e\n                    \u003cimg class=\"text-img\" src=\"static/img/logo5_white.png\"\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cscript\u003e var name = \"\\\"; document.write('Hello ' + name); \u003c/script\u003e\u003c/div\u003e\n                    \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/error_umbrella.png\" alt=\"Fail\" width

... [truncated 23346 tokens, 100537 bytes and 1487 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

32917/page -> status=200, body=1152 bytes, duration=208ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [27/27] http://127.0.0.1:32917/page -> status=200, body=1154 bytes, duration=197ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-results-3192687226.txt
[info] === Batch Request Summary ===
Total: 27, Sent: 27, Responses: 27, Filtered: 0, Transport errors: 0
Status distribution: map[200:25 500:2]

--- Request #1 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 245ms
request #1 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%2B
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-189119451.txt
Regexp Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 318ms
request #2 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%24
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-1664595299.txt
Regexp Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 236ms
request #3 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%7B
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2597406154.txt
Regexp Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 297ms
request #4 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%7D
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2552284303.txt
Regexp Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 286ms
request #5 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%5B
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2692819470.txt
Regexp Match: not found

--- Request #6 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 500
Size: 290 bytes
Duration: 311ms
request #6 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%5D
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-3517159841.txt
Regexp Match: not found

--- Request #7 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 500
Size: 290 bytes
Duration: 314ms
request #7 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%60
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-460086405.txt
Regexp Match: not found

--- Request #8 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 293ms
request #8 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%5C
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-3914949455.txt
Regexp Match: not found

--- Request #9 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 204ms
request #9 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 6

name=.
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2999881604.txt
Regexp Match: not found

--- Request #10 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 215ms
request #10 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 6

name=+
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-1616321264.txt
Regexp Match: not found

--- Request #11 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 240ms
request #11 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 6

name=-
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2991364935.txt
Regexp Match: not found

--- Request #12 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 209ms
request #12 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 6

name=_
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2525624672.txt
Regexp Match: not found

--- Request #13 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 196ms
request #13 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%21
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-756891317.txt
Regexp Match: not found

--- Request #14 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 209ms
request #14 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%2C
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2404929855.txt
Regexp Match: not found

--- Request #15 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 214ms
request #15 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%3F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-3589614692.txt
Regexp Match: not found

--- Request #16 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 233ms
request #16 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%3A
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-1730357303.txt
Regexp Match: not found

--- Request #17 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 209ms
request #17 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%2A
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-4076382213.txt
Regexp Match: not found

--- Request #18 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 223ms
request #18 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%26
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-3639100774.txt
Regexp Match: not found

--- Request #19 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 204ms
request #19 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%25
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-1982394430.txt
Regexp Match: not found

--- Request #20 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 221ms
request #20 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%40
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2450838775.txt
Regexp Match: not found

--- Request #21 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 220ms
request #21 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%23
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-811660263.txt
Regexp Match: not found

--- Request #22 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 226ms
request #22 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 6

name=~
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-535491857.txt
Regexp Match: not found

--- Request #23 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 230ms
request #23 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%7C
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-3259881948.txt
Regexp Match: not found

--- Request #24 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 217ms
request #24 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%5E
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-1670986057.txt
Regexp Match: not found

--- Request #25 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 216ms
request #25 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%0A
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2778999124.txt
Regexp Match: not found

--- Request #26 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1152 bytes
Duration: 208ms
request #26 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 8

name=%09
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-3824321412.txt
Regexp Match: not found

--- Request #27 ---
URL: http://127.0.0.1:32917/page
Path: /page
HTTPS: false
Status: 200
Size: 1154 bytes
Duration: 197ms
request #27 packet (preview):
POST /page HTTP/1.1
Host: 127.0.0.1:32917
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 11

name=%C3%A9
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-320155671.txt
Regexp Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /page | 200 | 1152 | 245ms | 
2 | /page | 200 | 1152 | 318ms | 
3 | /page | 200 | 1152 | 236ms | 
4 | /page | 200 | 1152 | 297ms | 
5 | /page | 200 | 1152 | 286ms | 
6 | /page | 500 | 290 | 311ms | 
7 | /page | 500 | 290 | 314ms | 
8 | /page | 200 | 1152 | 293ms | 
9 | /page | 200 | 1152 | 204ms | 
10 | /page | 200 | 1152 | 215ms | 
11 | /page | 200 | 1152 | 240ms | 
12 | /page | 200 | 1152 | 209ms | 
13 | /page | 200 | 1152 | 196ms | 
14 | /page | 200 | 1152 | 209ms | 
15 | /page | 200 | 1152 | 214ms | 
16 | /page | 200 | 1152 | 233ms | 
17 | /page | 200 | 1152 | 209ms | 
18 | /page | 200 | 1152 | 223ms | 
19 | /page | 200 | 1152 | 204ms | 
20 | /page | 200 | 1152 | 221ms | 
21 | /page | 200 | 1152 | 220ms | 
22 | /page | 200 | 1152 | 226ms | 
23 | /page | 200 | 1152 | 230ms | 
24 | /page | 200 | 1152 | 217ms | 
25 | /page | 200 | 1152 | 216ms | 
26 | /page | 200 | 1152 | 208ms | 
27 | /page | 200 | 1154 | 197ms | 

[info] multi-packet summary: requests=27, sent=27, responses=27, filtered=0, errors=0, status=map[200:25 500:2]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/9_do_http_request_probe_symbol_charset/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/9_do_http_request_probe_symbol_charset/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/9_do_http_request_probe_symbol_charset/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/9_do_http_request_probe_symbol_charset/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/9_do_http_request_probe_symbol_charset/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/9_do_http_request_probe_symbol_charset/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/4_session_20261201_04981/task_react-http12700132917the_main_goal_i-3Mqp1o3l/tool_calls/9_do_http_request_probe_symbol_charset/manifest.json)
