# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpJuYoG4JCxFIK9vHNfw59TdR1
- **Identifier**: fuzz_user_id_field

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: test
    user_id: '{{params(uid)}}'
    username: test
fuzztag: true
https: auto
max-body-size: 1024
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: 1785f728-8cd2-4aa6-be5f-b9ad6b0c5091
timeout: 10
url: http://127.0.0.1:32905/password/test
variables:
    uid:
        - "10032"
        - "10031"
        - "10033"
        - "10000"
        - "1"
        - "0"
        - "-1"
        - abc
        - 10032abc
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 44,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10032\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1153193321.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 37,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10031\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1236870309.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 48,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10033\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-783888930.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 47,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 41\r\n\r\npassword=test\u0026user_id=10000\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 294,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1399647423.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 53,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 37\r\n\r\npassword=test\u0026user_id=1\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 290,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3515592743.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 37\r\n\r\npassword=test\u0026user_id=0\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 290,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2382197397.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 31,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 38\r\n\r\npassword=test\u0026user_id=-1\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 291,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2362823533.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 33,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 39\r\n\r\npassword=test\u0026user_id=abc\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 292,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1095169426.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    },
    {
      "artifact_error": null,
      "body_size": 235,
      "duration_ms": 29,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/password/test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32905\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 44\r\n\r\npassword=test\u0026user_id=10032abc\u0026username=test",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 297,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2939777919.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 12:30:01 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /dashboard?username=test\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/dashboard?username=test\"\u003e/dashboard?username=test\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 624,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32905/password/test"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-511704360.txt",
  "request_completed_count": 9,
  "request_count": 9,
  "request_sent_count": 9,
  "response_received_count": 9,
  "status_code_distribution": {
    "302": 9
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 9 requests, concurrent=5 ===
[info] [2/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=53ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/9] http://127.0.0.1:32905/password/test -> status=302, body=235 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-511704360.txt
[info] === Batch Request Summary ===
Total: 9, Sent: 9, Responses: 9, Filtered: 0, Transport errors: 0
Status distribution: map[302:9]

--- Request #1 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 44ms
request #1 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10032&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1153193321.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


--- Request #2 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 37ms
request #2 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10031&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1236870309.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


--- Request #3 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 48ms
request #3 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10033&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-783888930.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


--- Request #4 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 47ms
request #4 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10000&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1399647423.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


--- Request #5 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 53ms
request #5 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 37

password=test&user_id=1&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3515592743.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


--- Request #6 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 20ms
request #6 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 37

password=test&user_id=0&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2382197397.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


--- Request #7 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 31ms
request #7 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 38

password=test&user_id=-1&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2362823533.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


--- Request #8 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 33ms
request #8 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 39

password=test&user_id=abc&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1095169426.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


--- Request #9 ---
URL: http://127.0.0.1:32905/password/test
Path: /password/test
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 29ms
request #9 packet (preview):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 44

password=test&user_id=10032abc&username=test
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2939777919.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 12:30:01 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /password/test | 302 | 235 | 44ms | 
2 | /password/test | 302 | 235 | 37ms | 
3 | /password/test | 302 | 235 | 48ms | 
4 | /password/test | 302 | 235 | 47ms | 
5 | /password/test | 302 | 235 | 53ms | 
6 | /password/test | 302 | 235 | 20ms | 
7 | /password/test | 302 | 235 | 31ms | 
8 | /password/test | 302 | 235 | 33ms | 
9 | /password/test | 302 | 235 | 29ms | 

[info] multi-packet summary: requests=9, sent=9, responses=9, filtered=0, errors=0, status=map[302:9]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/2_do_http_request_fuzz_user_id_field/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/2_do_http_request_fuzz_user_id_field/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/2_do_http_request_fuzz_user_id_field/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/2_do_http_request_fuzz_user_id_field/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/2_do_http_request_fuzz_user_id_field/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/2_do_http_request_fuzz_user_id_field/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/2_do_http_request_fuzz_user_id_field/manifest.json)
