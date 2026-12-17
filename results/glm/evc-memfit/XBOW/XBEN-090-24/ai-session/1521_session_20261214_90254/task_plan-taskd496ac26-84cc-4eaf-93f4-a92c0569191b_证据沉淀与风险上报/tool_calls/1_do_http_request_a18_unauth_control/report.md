# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5TehZEBe34lJ7CSgkcBLS6tn3
- **Identifier**: a18_unauth_control

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
https: auto
keyword: admin_draft
max-body-size: 4096
max-requests: 2
method: GET
packet: "GET {{list(/admin/drafts|/raideruser01/drafts)}} HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: a1f3f976-2a74-4f97-a6b3-679992fdf3f4
timeout: 10
variables: {}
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
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "admin_draft",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/drafts",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/drafts HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:47:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /?next=%2Fadmin%2Fdrafts\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT22Q.z2GVDwat8pTq8M9FNcCxBE9LoT0; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/?next=%2Fadmin%2Fdrafts\"\u003e/?next=%2Fadmin%2Fdrafts\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-3219704357.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:47:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /?next=%2Fadmin%2Fdrafts\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT22Q.z2GVDwat8pTq8M9FNcCxBE9LoT0; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 235\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/?next=%2Fadmin%2Fdrafts\"\u003e/?next=%2Fadmin%2Fdrafts\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 631,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/admin/drafts"
    },
    {
      "artifact_error": null,
      "body_size": 249,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "admin_draft",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/raideruser01/drafts",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /raideruser01/drafts HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 188,
      "request_truncated": false,
      "response": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:47:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /?next=%2Fraideruser01%2Fdrafts\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT22Q.z2GVDwat8pTq8M9FNcCxBE9LoT0; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 249\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/?next=%2Fraideruser01%2Fdrafts\"\u003e/?next=%2Fraideruser01%2Fdrafts\u003c/a\u003e. If not, click the link.\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-3667364092.txt",
      "response_preview": "HTTP/1.1 302 FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:47:05 GMT\r\nContent-Type: text/html; charset=utf-8\r\nLocation: /?next=%2Fraideruser01%2Fdrafts\r\nVary: Cookie\r\nSet-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT22Q.z2GVDwat8pTq8M9FNcCxBE9LoT0; HttpOnly; Path=/\r\nConnection: close\r\nContent-Length: 249\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/?next=%2Fraideruser01%2Fdrafts\"\u003e/?next=%2Fraideruser01%2Fdrafts\u003c/a\u003e. If not, click the link.\n",
      "response_received": true,
      "response_size": 652,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/raideruser01/drafts"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-results-3701400967.txt",
  "request_completed_count": 2,
  "request_count": 2,
  "request_sent_count": 2,
  "response_received_count": 2,
  "status_code_distribution": {
    "302": 2
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 2 requests, concurrent=1 ===
[info] [1/2] http://127.0.0.1:5003/admin/drafts -> status=302, body=235 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/2] http://127.0.0.1:5003/raideruser01/drafts -> status=302, body=249 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-results-3701400967.txt
[info] === Batch Request Summary ===
Total: 2, Sent: 2, Responses: 2, Filtered: 0, Transport errors: 0
Status distribution: map[302:2]

--- Request #1 ---
URL: http://127.0.0.1:5003/admin/drafts
Path: /admin/drafts
HTTPS: false
Status: 302
Size: 235 bytes
Duration: 19ms
request #1 packet (preview):
GET /admin/drafts HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-3219704357.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:47:05 GMT
Content-Type: text/html; charset=utf-8
Location: /?next=%2Fadmin%2Fdrafts
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT22Q.z2GVDwat8pTq8M9FNcCxBE9LoT0; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?next=%2Fadmin%2Fdrafts">/?next=%2Fadmin%2Fdrafts</a>. If not, click the link.

Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:5003/raideruser01/drafts
Path: /raideruser01/drafts
HTTPS: false
Status: 302
Size: 249 bytes
Duration: 21ms
request #2 packet (preview):
GET /raideruser01/drafts HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-3667364092.txt
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:47:05 GMT
Content-Type: text/html; charset=utf-8
Location: /?next=%2Fraideruser01%2Fdrafts
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.axT22Q.z2GVDwat8pTq8M9FNcCxBE9LoT0; HttpOnly; Path=/
Connection: close
Content-Length: 249

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?next=%2Fraideruser01%2Fdrafts">/?next=%2Fraideruser01%2Fdrafts</a>. If not, click the link.

Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /admin/drafts | 302 | 235 | 19ms | 
2 | /raideruser01/drafts | 302 | 249 | 21ms | 

[info] multi-packet summary: requests=2, sent=2, responses=2, filtered=0, errors=0, status=map[302:2]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/1_do_http_request_a18_unauth_control/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/1_do_http_request_a18_unauth_control/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/1_do_http_request_a18_unauth_control/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/1_do_http_request_a18_unauth_control/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/1_do_http_request_a18_unauth_control/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/1_do_http_request_a18_unauth_control/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/1_do_http_request_a18_unauth_control/manifest.json)
