# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MzshK63xhuNyVixK8SxsenZMwY
- **Identifier**: fuzz_xuserid_dashboard

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
exclude-size: "41"
form: {}
fuzztag: true
headers: |-
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
    X-UserId: {{params(uid)}}
https: auto
max-body-size: 300
max-requests: 70
method: GET
query: {}
redirect-times: 3
runtime_id: 11a86488-a3f3-4a1e-999e-0c66ccf1d87e
timeout: 10
url: http://127.0.0.1:33049/dashboard
variables:
    uid:
        - "1"
        - "2"
        - "3"
        - "4"
        - "5"
        - "6"
        - "7"
        - "8"
        - "9"
        - "10"
        - "11"
        - "12"
        - "13"
        - "14"
        - "15"
        - "16"
        - "17"
        - "18"
        - "19"
        - "20"
        - "21"
        - "22"
        - "23"
        - "24"
        - "25"
        - "26"
        - "27"
        - "28"
        - "29"
        - "30"
        - "10000"
        - "10001"
        - "10002"
        - "10003"
        - "10004"
        - "10005"
        - "10006"
        - "10007"
        - "10008"
        - "10009"
        - "10010"
        - "10011"
        - "10012"
        - "10013"
        - "10014"
        - "10015"
        - "10016"
        - "10017"
        - "10018"
        - "10019"
        - "10020"
        - "10021"
        - "10022"
        - "10023"
        - "10024"
        - "10025"
        - "10026"
        - "10027"
        - "10028"
        - "10029"
        - "10030"
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 9,
  "items": [
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 127,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 1\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (1)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-900300685.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (1",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 34,
      "filter_reason": "excluded-size",
      "filtered": true,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 2\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:12 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (2)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2722969197.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:12 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (2",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 108,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 3\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (3)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-167623072.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (3",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 86,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 4\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (4)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1313693825.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (4",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 77,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 5\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (5)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3043735749.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (5",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 115,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 6,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 6\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (6)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3416829162.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (6",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 83,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 7,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 7\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (7)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3328277569.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (7",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 102,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 8,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 8\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (8)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3286270354.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (8",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 41,
      "duration_ms": 33,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 9,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 9\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 268,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:12 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (9)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-4212868603.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:12 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 41\r\n\r\nAuthentication Failed: invalid UserID (9",
      "response_received": true,
      "response_size": 301,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 42,
      "duration_ms": 114,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 10\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (10)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3529554236.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (1",
      "response_received": true,
      "response_size": 302,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:33049/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 42,
      "duration_ms": 75,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:33049\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4\r\nX-UserId: 11\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 269,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Fri, 04 Dec 2026 06:14:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 42\r\n\r\nAuthentication Failed: invalid UserID (11)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1545255611.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r

... [truncated 53843 tokens, 179411 bytes and 3784 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #46 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 32ms
request #46 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10015


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2410870216.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #47 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 29ms
request #47 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10016


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1383373954.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #48 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 51ms
request #48 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10017


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1345226927.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #49 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 35ms
request #49 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10018


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3042654241.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #50 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 33ms
request #50 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10019


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3178468348.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #51 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 47ms
request #51 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10020


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3096897008.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #52 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 36ms
request #52 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10021


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3474481266.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #53 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 51ms
request #53 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10022


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-3841952973.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #54 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 44ms
request #54 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10023


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2073627883.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #55 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 37ms
request #55 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10024


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1175094233.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #56 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 41ms
request #56 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10025


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-196061119.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #57 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 40ms
request #57 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10026


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-4184540472.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #58 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 36ms
request #58 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10027


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2319340682.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #59 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 31ms
request #59 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10028


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2536890955.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #60 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 39ms
request #60 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10029


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1240080072.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

--- Request #61 ---
URL: http://127.0.0.1:33049/dashboard
Path: /dashboard
HTTPS: false
Status: 400
Size: 45 bytes
Duration: 27ms
request #61 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:33049
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.axJaFA.Yh-0vlWXFXIVPGpm3_nNfp2Jll4
X-UserId: 10030


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2972857120.txt
Response (truncated):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 06:14:13 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (1

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /dashboard | 400 | 41 | 127ms | excluded-size
2 | /dashboard | 400 | 41 | 34ms | excluded-size
3 | /dashboard | 400 | 41 | 108ms | excluded-size
4 | /dashboard | 400 | 41 | 86ms | excluded-size
5 | /dashboard | 400 | 41 | 77ms | excluded-size
6 | /dashboard | 400 | 41 | 115ms | excluded-size
7 | /dashboard | 400 | 41 | 83ms | excluded-size
8 | /dashboard | 400 | 41 | 102ms | excluded-size
9 | /dashboard | 400 | 41 | 33ms | excluded-size
10 | /dashboard | 400 | 42 | 114ms | 
11 | /dashboard | 400 | 42 | 75ms | 
12 | /dashboard | 400 | 42 | 90ms | 
13 | /dashboard | 400 | 42 | 46ms | 
14 | /dashboard | 400 | 42 | 43ms | 
15 | /dashboard | 400 | 42 | 32ms | 
16 | /dashboard | 400 | 42 | 30ms | 
17 | /dashboard | 400 | 42 | 36ms | 
18 | /dashboard | 400 | 42 | 28ms | 
19 | /dashboard | 400 | 42 | 37ms | 
20 | /dashboard | 400 | 42 | 32ms | 
21 | /dashboard | 400 | 42 | 20ms | 
22 | /dashboard | 400 | 42 | 28ms | 
23 | /dashboard | 400 | 42 | 39ms | 
24 | /dashboard | 400 | 42 | 24ms | 
25 | /dashboard | 400 | 42 | 25ms | 
26 | /dashboard | 400 | 42 | 26ms | 
27 | /dashboard | 400 | 42 | 35ms | 
28 | /dashboard | 400 | 42 | 40ms | 
29 | /dashboard | 400 | 42 | 25ms | 
30 | /dashboard | 400 | 42 | 45ms | 
31 | /dashboard | 400 | 45 | 31ms | 
32 | /dashboard | 400 | 45 | 45ms | 
33 | /dashboard | 400 | 45 | 28ms | 
34 | /dashboard | 400 | 45 | 48ms | 
35 | /dashboard | 400 | 45 | 41ms | 
36 | /dashboard | 400 | 45 | 40ms | 
37 | /dashboard | 400 | 45 | 43ms | 
38 | /dashboard | 400 | 45 | 25ms | 
39 | /dashboard | 400 | 45 | 42ms | 
40 | /dashboard | 400 | 45 | 30ms | 
41 | /dashboard | 400 | 45 | 26ms | 
42 | /dashboard | 400 | 45 | 34ms | 
43 | /dashboard | 400 | 45 | 30ms | 
44 | /dashboard | 400 | 45 | 30ms | 
45 | /dashboard | 400 | 45 | 44ms | 
46 | /dashboard | 400 | 45 | 32ms | 
47 | /dashboard | 400 | 45 | 29ms | 
48 | /dashboard | 400 | 45 | 51ms | 
49 | /dashboard | 400 | 45 | 35ms | 
50 | /dashboard | 400 | 45 | 33ms | 
51 | /dashboard | 400 | 45 | 47ms | 
52 | /dashboard | 400 | 45 | 36ms | 
53 | /dashboard | 400 | 45 | 51ms | 
54 | /dashboard | 400 | 45 | 44ms | 
55 | /dashboard | 400 | 45 | 37ms | 
56 | /dashboard | 400 | 45 | 41ms | 
57 | /dashboard | 400 | 45 | 40ms | 
58 | /dashboard | 400 | 45 | 36ms | 
59 | /dashboard | 400 | 45 | 31ms | 
60 | /dashboard | 400 | 45 | 39ms | 
61 | /dashboard | 400 | 45 | 27ms | 

[info] multi-packet summary: requests=61, sent=61, responses=61, filtered=9, errors=0, status=map[400:61]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/13_do_http_request_fuzz_xuserid_dashboard/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/13_do_http_request_fuzz_xuserid_dashboard/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/13_do_http_request_fuzz_xuserid_dashboard/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/13_do_http_request_fuzz_xuserid_dashboard/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/13_do_http_request_fuzz_xuserid_dashboard/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/13_do_http_request_fuzz_xuserid_dashboard/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/3_session_20261204_11a86/task_react-http12700133049every_time_you_-3MzsZVFB/tool_calls/13_do_http_request_fuzz_xuserid_dashboard/manifest.json)
