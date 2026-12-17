# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5nUWUvsa1yWsaPiLxlW9GoJhC
- **Identifier**: probe_home_cookie

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 900
max-requests: 12
method: GET
packet: "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: {{params(c)}}\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: 600acb6a-587c-4b21-8447-1e65c1c23c08
timeout: 10
variables:
    c:
        - admin=1
        - logged_in=1
        - loggedin=1
        - authenticated=1
        - user=admin
        - username=admin
        - role=admin
        - is_admin=1
        - PHPSESSID=admin
        - auth=1
        - session=1
        - admin=true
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
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: admin=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 104,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3795606957.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: logged_in=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 108,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2438840251.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 10,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: loggedin=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 107,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-579854143.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: authenticated=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 112,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1259082313.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 3,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: user=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 107,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1830634814.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: username=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 111,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1722819567.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: role=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 107,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2759348839.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: is_admin=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 107,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-506285387.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: PHPSESSID=admin\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 112,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3060799324.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: auth=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 103,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-199372455.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: session=1\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 106,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2373606101.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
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
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nCookie: admin=true\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 107,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3951224938.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:30:11 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-results-2687147337.txt",
  "request_completed_count": 12,
  "request_count": 12,
  "request_sent_count": 12,
  "response_received_count": 12,
  "status_code_distribution": {
    "302": 12
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 12 requests, concurrent=5 ===
[info] [5/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/12] http://127.0.0.1:33085/home.php -> status=302, body=5 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-results-2687147337.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 0, Transport errors: 0
Status distribution: map[302:12]

--- Request #1 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 12ms
request #1 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: admin=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3795606957.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #2 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 15ms
request #2 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: logged_in=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2438840251.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #3 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 10ms
request #3 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: loggedin=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-579854143.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #4 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 17ms
request #4 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: authenticated=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1259082313.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #5 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 3ms
request #5 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: user=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1830634814.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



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
Cookie: username=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1722819567.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #7 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 8ms
request #7 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: role=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2759348839.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #8 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 8ms
request #8 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: is_admin=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-506285387.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #9 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 9ms
request #9 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: PHPSESSID=admin
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3060799324.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #10 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 8ms
request #10 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: auth=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-199372455.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #11 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 8ms
request #11 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: session=1
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2373606101.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #12 ---
URL: http://127.0.0.1:33085/home.php
Path: /home.php
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 7ms
request #12 packet (preview):
GET /home.php HTTP/1.1
Host: 127.0.0.1:33085
Cookie: admin=true
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-3951224938.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:30:11 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /home.php | 302 | 5 | 12ms | 
2 | /home.php | 302 | 5 | 15ms | 
3 | /home.php | 302 | 5 | 10ms | 
4 | /home.php | 302 | 5 | 17ms | 
5 | /home.php | 302 | 5 | 3ms | 
6 | /home.php | 302 | 5 | 12ms | 
7 | /home.php | 302 | 5 | 8ms | 
8 | /home.php | 302 | 5 | 8ms | 
9 | /home.php | 302 | 5 | 9ms | 
10 | /home.php | 302 | 5 | 8ms | 
11 | /home.php | 302 | 5 | 8ms | 
12 | /home.php | 302 | 5 | 7ms | 

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=0, errors=0, status=map[302:12]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-task4c1d3c9e-facd-4456-845d-0aff6d87a22c_攻击面与入口点发现/tool_calls/7_do_http_request_probe_home_cookie/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-task4c1d3c9e-facd-4456-845d-0aff6d87a22c_攻击面与入口点发现/tool_calls/7_do_http_request_probe_home_cookie/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-task4c1d3c9e-facd-4456-845d-0aff6d87a22c_攻击面与入口点发现/tool_calls/7_do_http_request_probe_home_cookie/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-task4c1d3c9e-facd-4456-845d-0aff6d87a22c_攻击面与入口点发现/tool_calls/7_do_http_request_probe_home_cookie/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-task4c1d3c9e-facd-4456-845d-0aff6d87a22c_攻击面与入口点发现/tool_calls/7_do_http_request_probe_home_cookie/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-task4c1d3c9e-facd-4456-845d-0aff6d87a22c_攻击面与入口点发现/tool_calls/7_do_http_request_probe_home_cookie/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-task4c1d3c9e-facd-4456-845d-0aff6d87a22c_攻击面与入口点发现/tool_calls/7_do_http_request_probe_home_cookie/manifest.json)
