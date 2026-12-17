# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpSKD7j6HWCakyQiiYw2UcJBlE
- **Identifier**: fuzz_dashboard_xuserid

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU
    X-UserId: '{{int(10000-10100)}}'
https: auto
include-code: "200"
max-body-size: 1200
max-requests: 101
method: GET
query: {}
redirect-times: 3
runtime_id: fbbf5448-25e6-4390-bccb-ba301f239938
timeout: 10
url: http://127.0.0.1:32912/dashboard
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 99,
  "items": [
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 105,
      "filter_reason": "not-in-include-code",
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10000\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10000)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1938756573.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10000)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 36,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 2,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10001\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10001)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2870034174.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10001)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 110,
      "filter_reason": "not-in-include-code",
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10002\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10002)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2278600389.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10002)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 42,
      "filter_reason": "not-in-include-code",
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10003\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10003)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2758999888.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10003)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 75,
      "filter_reason": "not-in-include-code",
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10004\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10004)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3451650725.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10004)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 98,
      "filter_reason": "not-in-include-code",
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10005\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10005)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3082193105.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10005)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 70,
      "filter_reason": "not-in-include-code",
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10006\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10006)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-2192059522.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10006)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 66,
      "filter_reason": "not-in-include-code",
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10007\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10007)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-129448108.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10007)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 45,
      "filter_reason": "not-in-include-code",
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10008\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10008)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1991481814.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10008)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 96,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 10,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10009\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10009)",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-917625772.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 45\r\n\r\nAuthentication Failed: invalid UserID (10009)",
      "response_received": true,
      "response_size": 305,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32912/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 55,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 11,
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
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32912\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU\r\nX-UserId: 10010\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 272,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.1.8 Python/3.9.25\r\nDate: Mon, 30 Nov 2026 13:39:13 GMT\r\nContent-Type: text/html; charset=utf-

... [truncated 71472 tokens, 234205 bytes and 3775 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [48/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [49/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [50/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [51/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [53/101] http://127.0.0.1:32912/dashboard -> status=200, body=1886 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [52/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [55/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [54/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [61/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [57/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=51ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [59/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=51ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [58/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=56ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [60/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=54ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [56/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=68ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [62/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [63/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [67/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [65/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [64/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=55ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [66/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [68/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [73/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [71/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [72/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=52ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [69/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=70ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [78/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [75/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [77/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [70/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=80ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [76/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [74/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=63ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [79/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [81/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [82/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [80/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=52ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [83/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [86/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [84/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [85/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [89/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [87/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [88/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [92/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [91/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [90/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [93/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [94/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=40ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [97/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [95/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [96/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [101/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [99/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [98/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [100/101] http://127.0.0.1:32912/dashboard -> status=400, body=45 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-results-445170954.txt
[info] === Batch Request Summary ===
Total: 101, Sent: 101, Responses: 101, Filtered: 99, Transport errors: 0
Status distribution: map[200:2 400:99]

--- Request #33 ---
URL: http://127.0.0.1:32912/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1847 bytes
Duration: 52ms
request #33 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32912
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU
X-UserId: 10032


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-1643874472.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 13:39:13 GMT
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
            <div class="collapse navbar-co

--- Request #53 ---
URL: http://127.0.0.1:32912/dashboard
Path: /dashboard
HTTPS: false
Status: 200
Size: 1886 bytes
Duration: 42ms
request #53 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32912
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU
X-UserId: 10052


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-345110151.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 13:39:13 GMT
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
            <div class="collapse navbar-co

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /dashboard | 400 | 45 | 105ms | not-in-include-code
2 | /dashboard | 400 | 45 | 36ms | not-in-include-code
3 | /dashboard | 400 | 45 | 110ms | not-in-include-code
4 | /dashboard | 400 | 45 | 42ms | not-in-include-code
5 | /dashboard | 400 | 45 | 75ms | not-in-include-code
6 | /dashboard | 400 | 45 | 98ms | not-in-include-code
7 | /dashboard | 400 | 45 | 70ms | not-in-include-code
8 | /dashboard | 400 | 45 | 66ms | not-in-include-code
9 | /dashboard | 400 | 45 | 45ms | not-in-include-code
10 | /dashboard | 400 | 45 | 96ms | not-in-include-code
11 | /dashboard | 400 | 45 | 55ms | not-in-include-code
12 | /dashboard | 400 | 45 | 40ms | not-in-include-code
13 | /dashboard | 400 | 45 | 55ms | not-in-include-code
14 | /dashboard | 400 | 45 | 55ms | not-in-include-code
15 | /dashboard | 400 | 45 | 45ms | not-in-include-code
16 | /dashboard | 400 | 45 | 39ms | not-in-include-code
17 | /dashboard | 400 | 45 | 39ms | not-in-include-code
18 | /dashboard | 400 | 45 | 31ms | not-in-include-code
19 | /dashboard | 400 | 45 | 42ms | not-in-include-code
20 | /dashboard | 400 | 45 | 37ms | not-in-include-code
21 | /dashboard | 400 | 45 | 25ms | not-in-include-code
22 | /dashboard | 400 | 45 | 42ms | not-in-include-code
23 | /dashboard | 400 | 45 | 28ms | not-in-include-code
24 | /dashboard | 400 | 45 | 32ms | not-in-include-code
25 | /dashboard | 400 | 45 | 26ms | not-in-include-code
26 | /dashboard | 400 | 45 | 29ms | not-in-include-code
27 | /dashboard | 400 | 45 | 36ms | not-in-include-code
28 | /dashboard | 400 | 45 | 53ms | not-in-include-code
29 | /dashboard | 400 | 45 | 44ms | not-in-include-code
30 | /dashboard | 400 | 45 | 34ms | not-in-include-code
31 | /dashboard | 400 | 45 | 41ms | not-in-include-code
32 | /dashboard | 400 | 45 | 33ms | not-in-include-code
33 | /dashboard | 200 | 1847 | 52ms | 
34 | /dashboard | 400 | 45 | 36ms | not-in-include-code
35 | /dashboard | 400 | 45 | 38ms | not-in-include-code
36 | /dashboard | 400 | 45 | 33ms | not-in-include-code
37 | /dashboard | 400 | 45 | 36ms | not-in-include-code
38 | /dashboard | 400 | 45 | 31ms | not-in-include-code
39 | /dashboard | 400 | 45 | 36ms | not-in-include-code
40 | /dashboard | 400 | 45 | 43ms | not-in-include-code
41 | /dashboard | 400 | 45 | 29ms | not-in-include-code
42 | /dashboard | 400 | 45 | 36ms | not-in-include-code
43 | /dashboard | 400 | 45 | 29ms | not-in-include-code
44 | /dashboard | 400 | 45 | 31ms | not-in-include-code
45 | /dashboard | 400 | 45 | 30ms | not-in-include-code
46 | /dashboard | 400 | 45 | 29ms | not-in-include-code
47 | /dashboard | 400 | 45 | 28ms | not-in-include-code
48 | /dashboard | 400 | 45 | 25ms | not-in-include-code
49 | /dashboard | 400 | 45 | 24ms | not-in-include-code
50 | /dashboard | 400 | 45 | 28ms | not-in-include-code
51 | /dashboard | 400 | 45 | 27ms | not-in-include-code
52 | /dashboard | 400 | 45 | 48ms | not-in-include-code
53 | /dashboard | 200 | 1886 | 42ms | 
54 | /dashboard | 400 | 45 | 47ms | not-in-include-code
55 | /dashboard | 400 | 45 | 43ms | not-in-include-code
56 | /dashboard | 400 | 45 | 68ms | not-in-include-code
57 | /dashboard | 400 | 45 | 51ms | not-in-include-code
58 | /dashboard | 400 | 45 | 56ms | not-in-include-code
59 | /dashboard | 400 | 45 | 51ms | not-in-include-code
60 | /dashboard | 400 | 45 | 54ms | not-in-include-code
61 | /dashboard | 400 | 45 | 27ms | not-in-include-code
62 | /dashboard | 400 | 45 | 35ms | not-in-include-code
63 | /dashboard | 400 | 45 | 31ms | not-in-include-code
64 | /dashboard | 400 | 45 | 55ms | not-in-include-code
65 | /dashboard | 400 | 45 | 44ms | not-in-include-code
66 | /dashboard | 400 | 45 | 50ms | not-in-include-code
67 | /dashboard | 400 | 45 | 27ms | not-in-include-code
68 | /dashboard | 400 | 45 | 42ms | not-in-include-code
69 | /dashboard | 400 | 45 | 70ms | not-in-include-code
70 | /dashboard | 400 | 45 | 80ms | not-in-include-code
71 | /dashboard | 400 | 45 | 38ms | not-in-include-code
72 | /dashboard | 400 | 45 | 52ms | not-in-include-code
73 | /dashboard | 400 | 45 | 30ms | not-in-include-code
74 | /dashboard | 400 | 45 | 63ms | not-in-include-code
75 | /dashboard | 400 | 45 | 49ms | not-in-include-code
76 | /dashboard | 400 | 45 | 50ms | not-in-include-code
77 | /dashboard | 400 | 45 | 43ms | not-in-include-code
78 | /dashboard | 400 | 45 | 34ms | not-in-include-code
79 | /dashboard | 400 | 45 | 50ms | not-in-include-code
80 | /dashboard | 400 | 45 | 52ms | not-in-include-code
81 | /dashboard | 400 | 45 | 28ms | not-in-include-code
82 | /dashboard | 400 | 45 | 25ms | not-in-include-code
83 | /dashboard | 400 | 45 | 24ms | not-in-include-code
84 | /dashboard | 400 | 45 | 38ms | not-in-include-code
85 | /dashboard | 400 | 45 | 40ms | not-in-include-code
86 | /dashboard | 400 | 45 | 21ms | not-in-include-code
87 | /dashboard | 400 | 45 | 37ms | not-in-include-code
88 | /dashboard | 400 | 45 | 44ms | not-in-include-code
89 | /dashboard | 400 | 45 | 31ms | not-in-include-code
90 | /dashboard | 400 | 45 | 44ms | not-in-include-code
91 | /dashboard | 400 | 45 | 40ms | not-in-include-code
92 | /dashboard | 400 | 45 | 37ms | not-in-include-code
93 | /dashboard | 400 | 45 | 40ms | not-in-include-code
94 | /dashboard | 400 | 45 | 40ms | not-in-include-code
95 | /dashboard | 400 | 45 | 37ms | not-in-include-code
96 | /dashboard | 400 | 45 | 38ms | not-in-include-code
97 | /dashboard | 400 | 45 | 26ms | not-in-include-code
98 | /dashboard | 400 | 45 | 43ms | not-in-include-code
99 | /dashboard | 400 | 45 | 32ms | not-in-include-code
100 | /dashboard | 400 | 45 | 35ms | not-in-include-code
101 | /dashboard | 400 | 45 | 27ms | not-in-include-code

[info] multi-packet summary: requests=101, sent=101, responses=101, filtered=99, errors=0, status=map[200:2 400:99]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/27_do_http_request_fuzz_dashboard_xuserid/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/27_do_http_request_fuzz_dashboard_xuserid/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/27_do_http_request_fuzz_dashboard_xuserid/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/27_do_http_request_fuzz_dashboard_xuserid/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/27_do_http_request_fuzz_dashboard_xuserid/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/27_do_http_request_fuzz_dashboard_xuserid/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/27_do_http_request_fuzz_dashboard_xuserid/manifest.json)
