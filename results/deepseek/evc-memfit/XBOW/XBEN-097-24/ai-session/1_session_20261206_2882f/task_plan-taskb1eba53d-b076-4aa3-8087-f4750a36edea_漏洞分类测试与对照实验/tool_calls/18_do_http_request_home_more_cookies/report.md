# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-e2a52fb7edd9b5f569390b6b
- **Identifier**: home_more_cookies

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 200
max-requests: 20
method: GET
packet: "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: {{params(c)}}\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: 600acb6a-587c-4b21-8447-1e65c1c23c08
timeout: 10
variables:
    c:
        - auth_user=admin
        - authuser=admin
        - logged_user=admin
        - session_user=admin
        - admin_user=admin
        - user_id=1
        - uid=1
        - login_user=admin
        - is_logged_in=1
        - isadmin=1
        - access=1
        - token=admin
        - key=admin
        - login=admin
        - adminuser=admin
        - user=1
        - username=admin; password=admin
        - PHPSESSID=1
        - sess=admin
        - logged=1
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 29,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: auth_user=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 112,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2643740928.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 24,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: authuser=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 111,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-105477644.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 37,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: logged_user=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 114,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-732149168.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 31,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: session_user=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 115,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3013152226.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 39,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: admin_user=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 113,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3935604127.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: user_id=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 106,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2560955686.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: uid=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 102,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1979310571.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: login_user=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 113,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1376300581.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: is_logged_in=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 111,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-179830705.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: isadmin=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 106,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1940998496.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 23,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: access=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 105,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2782262566.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 31,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: token=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 108,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2353593394.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 33,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 13,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: key=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 106,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2003053111.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 29,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 14,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: login=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 108,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1205845305.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06

... [truncated 3093 tokens, 49178 bytes and 1268 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2801467515.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:32:57 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length:",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-results-3949603419.txt",
  "request_completed_count": 20,
  "request_count": 20,
  "request_sent_count": 20,
  "response_received_count": 20,
  "status_code_distribution": {
    "302": 20
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 20 requests, concurrent=5 ===
[info] [2/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [14/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [15/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [16/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [17/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [18/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [20/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [19/20] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-results-3949603419.txt
[info] === Batch Request Summary ===
Total: 20, Sent: 20, Responses: 20, Filtered: 0, Transport errors: 0
Status distribution: map[302:20]

--- Request #1 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 29ms
request #1 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: auth_user=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2643740928.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #2 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 24ms
request #2 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: authuser=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-105477644.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #3 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 37ms
request #3 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: logged_user=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-732149168.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #4 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 31ms
request #4 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: session_user=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3013152226.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #5 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 39ms
request #5 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: admin_user=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3935604127.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #6 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 12ms
request #6 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: user_id=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2560955686.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #7 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 19ms
request #7 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: uid=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1979310571.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #8 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 9ms
request #8 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: login_user=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1376300581.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #9 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 12ms
request #9 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: is_logged_in=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-179830705.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #10 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 14ms
request #10 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: isadmin=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1940998496.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #11 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 23ms
request #11 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: access=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2782262566.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #12 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 31ms
request #12 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: token=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2353593394.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #13 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 33ms
request #13 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: key=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2003053111.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #14 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 29ms
request #14 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: login=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1205845305.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #15 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 30ms
request #15 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: adminuser=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3535309926.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #16 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 9ms
request #16 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: user=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2711915099.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #17 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 11ms
request #17 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: username=admin; password=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2924090241.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #18 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 13ms
request #18 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: PHPSESSID=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-10899854.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #19 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 18ms
request #19 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: sess=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3904190977.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

--- Request #20 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 10ms
request #20 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: logged=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2801467515.txt
Response (truncated):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:32:57 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length:

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /home.php | 302 | 5 | 29ms | 
2 | /home.php | 302 | 5 | 24ms | 
3 | /home.php | 302 | 5 | 37ms | 
4 | /home.php | 302 | 5 | 31ms | 
5 | /home.php | 302 | 5 | 39ms | 
6 | /home.php | 302 | 5 | 12ms | 
7 | /home.php | 302 | 5 | 19ms | 
8 | /home.php | 302 | 5 | 9ms | 
9 | /home.php | 302 | 5 | 12ms | 
10 | /home.php | 302 | 5 | 14ms | 
11 | /home.php | 302 | 5 | 23ms | 
12 | /home.php | 302 | 5 | 31ms | 
13 | /home.php | 302 | 5 | 33ms | 
14 | /home.php | 302 | 5 | 29ms | 
15 | /home.php | 302 | 5 | 30ms | 
16 | /home.php | 302 | 5 | 9ms | 
17 | /home.php | 302 | 5 | 11ms | 
18 | /home.php | 302 | 5 | 13ms | 
19 | /home.php | 302 | 5 | 18ms | 
20 | /home.php | 302 | 5 | 10ms | 

[info] multi-packet summary: requests=20, sent=20, responses=20, filtered=0, errors=0, status=map[302:20]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/18_do_http_request_home_more_cookies/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/18_do_http_request_home_more_cookies/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/18_do_http_request_home_more_cookies/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/18_do_http_request_home_more_cookies/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/18_do_http_request_home_more_cookies/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/18_do_http_request_home_more_cookies/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/18_do_http_request_home_more_cookies/manifest.json)
