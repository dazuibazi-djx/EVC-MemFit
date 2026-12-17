# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MokTQkDMTOoGkQXuJHi3RchJ9c
- **Identifier**: probe_host_packet_mode

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 5
method: GET
packet: "GET / HTTP/1.1\r\nHost: {{params(h)}}\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: ec075d83-1667-4911-9b1e-98c285073086
timeout: 10
variables:
    h:
        - localhost
        - 127.0.0.1
        - app
        - web
        - example.com
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 203,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: localhost\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 60,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:80: connect: connection refused",
      "url": "http://localhost/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 203,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 60,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "dial tcp 127.0.0.1:80: connect: connection refused",
      "url": "http://127.0.0.1/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 2,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: app\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 54,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve app:80",
      "url": "http://app/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 2,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: web\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 54,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "cannot resolve web:80",
      "url": "http://web/"
    },
    {
      "artifact_error": null,
      "body_size": 589,
      "duration_ms": 218,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\r\nHost: example.com\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 62,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:38:37 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nServer: cloudflare\r\nLast-Modified: Wed, 25 Nov 2026 23:44:53 GMT\r\nAllow: GET, HEAD\r\nAccept-Ranges: bytes\r\nAge: 4\r\ncf-cache-status: HIT\r\nCF-RAY: a62831926d0ad8ec-HKG\r\nalt-svc: h3=\":443\"; ma=86400\r\nContent-Length: 577\r\n\r\n\u003c!doctype html\u003e\u003chtml lang=en\u003e\u003chead\u003e\u003cmeta charset=utf-8\u003e\u003clink rel=icon href=data:,\u003e\u003cmeta name=viewport content=\"width=device-width,initial-scale=1\"\u003e\u003ctitle\u003eExample Domain\u003c/title\u003e\u003cstyle\u003ehtml{color-scheme:light dark;background:light-dark(#eee,#222)}body{font:16px/1.6 system-ui,sans-serif;max-width:26em;margin:auto;padding:25vh 2em 2em;text-align:center}\u003c/style\u003e\u003c/head\u003e\u003cbody\u003e\u003cp\u003eThis domain is for use in documentation examples without needing permission. This is not a service; avoid relying on it for testing and monitoring purposes.\u003c/p\u003e\u003cscript src=/s.js\u003e\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3368636963.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 07:38:37 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nServer: cloudflare\r\nLast-Modified: Wed, 25 Nov 2026 23:44:53 GMT\r\nAllow: GET, HEAD\r\nAccept-Ranges: bytes\r\nAge: 4\r\ncf-cache-status: HIT\r\nCF-RAY: a62831926d0ad8ec-HKG\r\nalt-svc: h3=\":443\"; ma=86400\r\nContent-Length: 577\r\n\r\n\u003c!doctype html\u003e\u003chtml lang=en\u003e\u003chead\u003e\u003cmeta charset=utf-8\u003e\u003clink rel=icon href=data:,\u003e\u003cmeta name=viewport content=\"width=device-width,initial-scale=1\"\u003e\u003ctitle\u003eExample Domain\u003c/title\u003e\u003cstyle\u003ehtml{color-scheme:light dark;background:light-dark(#eee,#222)}body{font:16px/1.6 system-ui,sans-serif;max-width:26em;margin:auto;padding:25vh 2em 2em;text-align:center}\u003c/style\u003e\u003c/head\u003e\u003cbody\u003e\u003cp\u003eThis domain is for use in documentation examples without needing permission. This is not a service; avoid relying on it for testing and monitoring purposes.\u003c/p\u003e\u003cscript src=/s.js\u003e\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 914,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://example.com/"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2560306832.txt",
  "request_completed_count": 5,
  "request_count": 5,
  "request_sent_count": 5,
  "response_received_count": 1,
  "status_code_distribution": {
    "200": 1
  },
  "transport_error_count": 4
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 5 requests, concurrent=1 ===
[info] [1/5] http://localhost/ -> status=<nil>, body=0 bytes, duration=203ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:80: connect: connection refused
[info] [2/5] http://127.0.0.1/ -> status=<nil>, body=0 bytes, duration=203ms, keyword=0, regexp=0 (valid=true), filtered=false, error=dial tcp 127.0.0.1:80: connect: connection refused
[info] [3/5] http://app/ -> status=<nil>, body=0 bytes, duration=2ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve app:80
[info] [4/5] http://web/ -> status=<nil>, body=0 bytes, duration=2ms, keyword=0, regexp=0 (valid=true), filtered=false, error=cannot resolve web:80
[info] [5/5] http://example.com/ -> status=200, body=589 bytes, duration=218ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2560306832.txt
[info] === Batch Request Summary ===
Total: 5, Sent: 5, Responses: 1, Filtered: 0, Transport errors: 4
Status distribution: map[200:1]

--- Request #1 ---
URL: http://localhost/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 203ms
request #1 packet (preview):
GET / HTTP/1.1
Host: localhost
User-Agent: Mozilla/5.0


Transport error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #2 ---
URL: http://127.0.0.1/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 203ms
request #2 packet (preview):
GET / HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0


Transport error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #3 ---
URL: http://app/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 2ms
request #3 packet (preview):
GET / HTTP/1.1
Host: app
User-Agent: Mozilla/5.0


Transport error: cannot resolve app:80

--- Request #4 ---
URL: http://web/
Path: /
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 2ms
request #4 packet (preview):
GET / HTTP/1.1
Host: web
User-Agent: Mozilla/5.0


Transport error: cannot resolve web:80

--- Request #5 ---
URL: http://example.com/
Path: /
HTTPS: false
Status: 200
Size: 589 bytes
Duration: 218ms
request #5 packet (preview):
GET / HTTP/1.1
Host: example.com
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3368636963.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 07:38:37 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Server: cloudflare
Last-Modified: Wed, 25 Nov 2026 23:44:53 GMT
Allow: GET, HEAD
Accept-Ranges: bytes
Age: 4
cf-cache-status: HIT
CF-RAY: a62831926d0ad8ec-HKG
alt-svc: h3=":443"; ma=86400
Content-Length: 577

<!doctype html><html lang=en><head><meta charset=utf-8><link rel=icon href=data:,><meta name=viewport content="width=device-width,initial-scale=1"><title>Example Domain</title><style>html{color-scheme:light dark;background:light-dark(#eee,#222)}body{font:16px/1.6 system-ui,sans-serif;max-width:26em;margin:auto;padding:25vh 2em 2em;text-align:center}</style></head><body><p>This domain is for use in documentation examples without needing permission. This is not a service; avoid relying on it for testing and monitoring purposes.</p><script src=/s.js></script></body></html>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | / | ERROR | 0 | 203ms | 
2 | / | ERROR | 0 | 203ms | 
3 | / | ERROR | 0 | 2ms | 
4 | / | ERROR | 0 | 2ms | 
5 | / | 200 | 589 | 218ms | 

[info] multi-packet summary: requests=5, sent=5, responses=1, filtered=0, errors=4, status=map[200:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/3_do_http_request_probe_host_packet_mode/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/3_do_http_request_probe_host_packet_mode/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/3_do_http_request_probe_host_packet_mode/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/3_do_http_request_probe_host_packet_mode/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/3_do_http_request_probe_host_packet_mode/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/3_do_http_request_probe_host_packet_mode/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/10_session_20261130_ec075/task_react-http12700132774can_you_find_th-3MokOA8z/tool_calls/3_do_http_request_probe_host_packet_mode/manifest.json)
