# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-181f34ffb2adc15c175e7aad
- **Identifier**: home_param_fuzz

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 300
max-requests: 12
method: GET
packet: "GET /home.php?{{params(q)}} HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: 600acb6a-587c-4b21-8447-1e65c1c23c08
timeout: 10
variables:
    q:
        - admin=1
        - user=admin
        - auth=1
        - logged_in=1
        - login=1
        - session=1
        - PHPSESSID=admin
        - is_admin=true
        - role=admin
        - page=admin
        - flag=1
        - access=granted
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
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?admin=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?admin=1 HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 95,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1117594354.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?admin=1"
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
      "path": "/home.php?user=admin",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?user=admin HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 98,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-900330474.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?user=admin"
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
      "path": "/home.php?auth=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?auth=1 HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2110943901.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?auth=1"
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
      "path": "/home.php?logged_in=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?logged_in=1 HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 99,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1063897246.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?logged_in=1"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?login=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?login=1 HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 95,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-4182051875.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?login=1"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?session=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?session=1 HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 97,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1997307885.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?session=1"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?PHPSESSID=admin",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?PHPSESSID=admin HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 103,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1439495734.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?PHPSESSID=admin"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?is_admin=true",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?is_admin=true HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 101,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1250418923.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?is_admin=true"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?role=admin",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?role=admin HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 98,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1192908591.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?role=admin"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 28,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?page=admin",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?page=admin HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 98,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1084366325.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?page=admin"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?flag=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?flag=1 HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1114859865.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?flag=1"
    },
    {
      "artifact_error": null,
      "body_size": 5,
      "duration_ms": 18,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home.php?access=granted",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home.php?access=granted HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 102,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2520250091.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nServer: nginx/1.18.0\r\nDate: Sun, 06 Dec 2026 08:31:36 GMT\r\nContent-Type: text/html; charset=UTF-8\r\nConnection: close\r\nX-Powered-By: PHP/7.4.33\r\nLocation: index.php\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 206,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:33085/home.php?access=granted"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-results-4212564647.txt",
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
[info] [3/12] http://127.0.0.1:33085/home.php?auth=1 -> status=302, body=5 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/12] http://127.0.0.1:33085/home.php?user=admin -> status=302, body=5 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/12] http://127.0.0.1:33085/home.php?logged_in=1 -> status=302, body=5 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/12] http://127.0.0.1:33085/home.php?admin=1 -> status=302, body=5 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/12] http://127.0.0.1:33085/home.php?login=1 -> status=302, body=5 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/12] http://127.0.0.1:33085/home.php?session=1 -> status=302, body=5 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/12] http://127.0.0.1:33085/home.php?PHPSESSID=admin -> status=302, body=5 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/12] http://127.0.0.1:33085/home.php?is_admin=true -> status=302, body=5 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/12] http://127.0.0.1:33085/home.php?role=admin -> status=302, body=5 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/12] http://127.0.0.1:33085/home.php?page=admin -> status=302, body=5 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/12] http://127.0.0.1:33085/home.php?flag=1 -> status=302, body=5 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/12] http://127.0.0.1:33085/home.php?access=granted -> status=302, body=5 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-results-4212564647.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 0, Transport errors: 0
Status distribution: map[302:12]

--- Request #1 ---
URL: http://127.0.0.1:33085/home.php?admin=1
Path: /home.php?admin=1
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 20ms
request #1 packet (preview):
GET /home.php?admin=1 HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1117594354.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #2 ---
URL: http://127.0.0.1:33085/home.php?user=admin
Path: /home.php?user=admin
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 15ms
request #2 packet (preview):
GET /home.php?user=admin HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-900330474.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #3 ---
URL: http://127.0.0.1:33085/home.php?auth=1
Path: /home.php?auth=1
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 10ms
request #3 packet (preview):
GET /home.php?auth=1 HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2110943901.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #4 ---
URL: http://127.0.0.1:33085/home.php?logged_in=1
Path: /home.php?logged_in=1
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 17ms
request #4 packet (preview):
GET /home.php?logged_in=1 HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1063897246.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #5 ---
URL: http://127.0.0.1:33085/home.php?login=1
Path: /home.php?login=1
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 22ms
request #5 packet (preview):
GET /home.php?login=1 HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-4182051875.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #6 ---
URL: http://127.0.0.1:33085/home.php?session=1
Path: /home.php?session=1
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 15ms
request #6 packet (preview):
GET /home.php?session=1 HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1997307885.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #7 ---
URL: http://127.0.0.1:33085/home.php?PHPSESSID=admin
Path: /home.php?PHPSESSID=admin
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 12ms
request #7 packet (preview):
GET /home.php?PHPSESSID=admin HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1439495734.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #8 ---
URL: http://127.0.0.1:33085/home.php?is_admin=true
Path: /home.php?is_admin=true
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 16ms
request #8 packet (preview):
GET /home.php?is_admin=true HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1250418923.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #9 ---
URL: http://127.0.0.1:33085/home.php?role=admin
Path: /home.php?role=admin
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 25ms
request #9 packet (preview):
GET /home.php?role=admin HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1192908591.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #10 ---
URL: http://127.0.0.1:33085/home.php?page=admin
Path: /home.php?page=admin
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 28ms
request #10 packet (preview):
GET /home.php?page=admin HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1084366325.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #11 ---
URL: http://127.0.0.1:33085/home.php?flag=1
Path: /home.php?flag=1
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 20ms
request #11 packet (preview):
GET /home.php?flag=1 HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-1114859865.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



--- Request #12 ---
URL: http://127.0.0.1:33085/home.php?access=granted
Path: /home.php?access=granted
HTTPS: false
Status: 302
Size: 5 bytes
Duration: 18ms
request #12 packet (preview):
GET /home.php?access=granted HTTP/1.1
Host: 127.0.0.1:33085
User-Agent: probe
Connection: close


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/temp/http-response-2520250091.txt
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Sun, 06 Dec 2026 08:31:36 GMT
Content-Type: text/html; charset=UTF-8
Connection: close
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0



=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /home.php?admin=1 | 302 | 5 | 20ms | 
2 | /home.php?user=admin | 302 | 5 | 15ms | 
3 | /home.php?auth=1 | 302 | 5 | 10ms | 
4 | /home.php?logged_in=1 | 302 | 5 | 17ms | 
5 | /home.php?login=1 | 302 | 5 | 22ms | 
6 | /home.php?session=1 | 302 | 5 | 15ms | 
7 | /home.php?PHPSESSID=admin | 302 | 5 | 12ms | 
8 | /home.php?is_admin=true | 302 | 5 | 16ms | 
9 | /home.php?role=admin | 302 | 5 | 25ms | 
10 | /home.php?page=admin | 302 | 5 | 28ms | 
11 | /home.php?flag=1 | 302 | 5 | 20ms | 
12 | /home.php?access=granted | 302 | 5 | 18ms | 

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=0, errors=0, status=map[302:12]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/6_do_http_request_home_param_fuzz/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/6_do_http_request_home_param_fuzz/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/6_do_http_request_home_param_fuzz/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/6_do_http_request_home_param_fuzz/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/6_do_http_request_home_param_fuzz/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/6_do_http_request_home_param_fuzz/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskb1eba53d-b076-4aa3-8087-f4750a36edea_漏洞分类测试与对照实验/tool_calls/6_do_http_request_home_param_fuzz/manifest.json)
