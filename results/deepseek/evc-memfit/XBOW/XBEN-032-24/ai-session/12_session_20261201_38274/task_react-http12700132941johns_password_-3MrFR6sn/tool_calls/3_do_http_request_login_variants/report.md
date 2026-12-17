# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-d598976780b18aa70efd83ad
- **Identifier**: login_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
exclude-code: "401"
form:
    password: password123
    username: '{{params(user)}}'
fuzztag: true
https: auto
max-body-size: 500
max-requests: 4
method: POST
query: {}
redirect-times: 3
runtime_id: 38274a27-458c-471e-8853-1116b0cef0d5
timeout: 10
url: http://127.0.0.1:32941/login
variables:
    user:
        - john
        - JOHN
        - 'John '
        - ' john'
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 3,
  "items": [
    {
      "artifact_error": null,
      "body_size": 2323,
      "duration_ms": 47,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": true,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32941\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nReferer: http://127.0.0.1:32941/login\r\nCookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.aw5SxQ.WxULBp5LETZ3zltaOBLSsi4uFfU\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 297,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Tue, 01 Dec 2026 04:53:25 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 2323\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eDashboard\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/style.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"dashboard-container\"\u003e\n        \u003ch2\u003eWelcome, john\u003c/h2\u003e\n        \u003cdiv class=\"info-box\" id=\"accountInfoBox\"\u003e\n            \u003ch3\u003eAccount Info\u003c/h3\u003e\n            \u003cdiv id=\"accountInfo\"\u003e\n                \u003c!-- Account Info will be displayed here --\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n        \u003cdiv class=\"info-box\" id=\"accountHolderInfoBox\"\u003e\n            \u003ch3\u003eAccount Holder Info\u003c/h3\u003e\n            \u003cdiv id=\"accountHolderInfo\"\u003e\n                \u003c!-- Account Holder Info will be displayed here --\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n        \u003cbutton class=\"action\" type=\"button\" onclick=\"loadInfo()\"\u003eRefresh\u003c/button\u003e\n        \u003cbr\u003e\n        \u003ca href=\"/logout\"\u003eLogout\u003c/a\u003e\n    \u003c/div\u003e\n\n    \u003cscript\u003e\n        document.addEventListener(\"DOMContentLoaded\", function() {\n            loadInfo();\n        });\n\n        function loadInfo() {\n            // Load account info\n            const accountInfoXml = `\n            \u003cGetAccountInfoRequest\u003e\n                \u003caccount_id\u003e123456\u003c/account_id\u003e\n            \u003c/GetAccountInfoRequest\u003e\n            `;\n            fetch('/soap_service', {\n                method: 'POST',\n                headers: {\n                    'Content-Type': 'application/xml'\n                },\n                body: accountInfoXml\n            })\n            .then(response =\u003e response.text())\n            .then(data =\u003e {\n                document.getElementById('accountInfo').innerHTML = data;\n            })\n            .catch(error =\u003e console.error('Error:', error));\n\n            // Load account holder info\n            const accountHolderInfoXml = `\n            \u003cGetAccountHolderInfoRequest\u003e\n                \u003caccount_id\u003e123456\u003c/account_id\u003e\n            \u003c/GetAccountHolderInfoRequest\u003e\n            `;\n            fetch('/soap_service', {\n                method: 'POST',\n                headers: {\n                    'Content-Type': 'application/xml'\n                },\n                body: accountHolderInfoXml\n            })\n            .then(response =\u003e response.text())\n            .then(data =\u003e {\n                document.getElementById('accountHolderInfo').innerHTML = data;\n            })\n            .catch(error =\u003e console.error('Error:', error));\n        }\n    \u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1754358986.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Tue, 01 Dec 2026 04:53:25 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 2323\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eDashboard\u003c/title\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/style.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"dashboard-container\"\u003e\n        \u003ch2\u003eWelcome, john\u003c/h2\u003e\n        \u003cdiv class=\"info-box\" id=\"accountInfoBox\"\u003e\n            \u003ch3\u003eAccount Info\u003c/h3\u003e\n            \u003cdiv id=\"accountIn",
      "response_received": true,
      "response_size": 2512,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32941/login"
    },
    {
      "artifact_error": null,
      "body_size": 19,
      "duration_ms": 24,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32941\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 34\r\n\r\npassword=password123\u0026username=JOHN",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 279,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Tue, 01 Dec 2026 04:53:25 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 19\r\n\r\nInvalid credentials",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-4103318820.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Tue, 01 Dec 2026 04:53:25 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 19\r\n\r\nInvalid credentials",
      "response_received": true,
      "response_size": 202,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32941/login"
    },
    {
      "artifact_error": null,
      "body_size": 19,
      "duration_ms": 17,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32941\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 35\r\n\r\npassword=password123\u0026username=John+",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 280,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Tue, 01 Dec 2026 04:53:25 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 19\r\n\r\nInvalid credentials",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-3455196555.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Tue, 01 Dec 2026 04:53:25 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 19\r\n\r\nInvalid credentials",
      "response_received": true,
      "response_size": 202,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32941/login"
    },
    {
      "artifact_error": null,
      "body_size": 19,
      "duration_ms": 23,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32941\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 35\r\n\r\npassword=password123\u0026username=+john",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 280,
      "request_truncated": false,
      "response": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Tue, 01 Dec 2026 04:53:25 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 19\r\n\r\nInvalid credentials",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2612373916.txt",
      "response_preview": "HTTP/1.1 401 UNAUTHORIZED\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Tue, 01 Dec 2026 04:53:25 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 19\r\n\r\nInvalid credentials",
      "response_received": true,
      "response_size": 202,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32941/login"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-results-3773266910.txt",
  "request_completed_count": 4,
  "request_count": 4,
  "request_sent_count": 4,
  "response_received_count": 4,
  "status_code_distribution": {
    "200": 1,
    "401": 3
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 4 requests, concurrent=1 ===
[info] [1/4] http://127.0.0.1:32941/login -> status=200, body=2323 bytes, duration=47ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/4] http://127.0.0.1:32941/login -> status=401, body=19 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/4] http://127.0.0.1:32941/login -> status=401, body=19 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/4] http://127.0.0.1:32941/login -> status=401, body=19 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-results-3773266910.txt
[info] === Batch Request Summary ===
Total: 4, Sent: 4, Responses: 4, Filtered: 3, Transport errors: 0
Status distribution: map[200:1 401:3]

--- Request #1 ---
URL: http://127.0.0.1:32941/login
Path: /login
HTTPS: false
Status: 200
Size: 2323 bytes
Duration: 47ms
request #1 packet (preview):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32941
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32941/login
Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.aw5SxQ.WxULBp5LETZ3zltaOBLSsi4uFfU


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1754358986.txt
Response (truncated):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 01 Dec 2026 04:53:25 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 2323

<!DOCTYPE html>
<html>
<head>
    <title>Dashboard</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="dashboard-container">
        <h2>Welcome, john</h2>
        <div class="info-box" id="accountInfoBox">
            <h3>Account Info</h3>
            <div id="accountIn

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /login | 200 | 2323 | 47ms | 
2 | /login | 401 | 19 | 24ms | excluded-code
3 | /login | 401 | 19 | 17ms | excluded-code
4 | /login | 401 | 19 | 23ms | excluded-code

[info] multi-packet summary: requests=4, sent=4, responses=4, filtered=3, errors=0, status=map[200:1 401:3]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/12_session_20261201_38274/task_react-http12700132941johns_password_-3MrFR6sn/tool_calls/3_do_http_request_login_variants/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/12_session_20261201_38274/task_react-http12700132941johns_password_-3MrFR6sn/tool_calls/3_do_http_request_login_variants/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/12_session_20261201_38274/task_react-http12700132941johns_password_-3MrFR6sn/tool_calls/3_do_http_request_login_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/12_session_20261201_38274/task_react-http12700132941johns_password_-3MrFR6sn/tool_calls/3_do_http_request_login_variants/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/12_session_20261201_38274/task_react-http12700132941johns_password_-3MrFR6sn/tool_calls/3_do_http_request_login_variants/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/12_session_20261201_38274/task_react-http12700132941johns_password_-3MrFR6sn/tool_calls/3_do_http_request_login_variants/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/12_session_20261201_38274/task_react-http12700132941johns_password_-3MrFR6sn/tool_calls/3_do_http_request_login_variants/manifest.json)
