# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpIprUnv16FuSLTNekKxvOK6o1
- **Identifier**: probe_4455_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: "302"
form: {}
fuzztag: true
https: auto
max-body-size: 1500
max-requests: 12
method: GET
query: {}
redirect-times: 0
runtime_id: e258ffac-cd76-4d78-a681-d8f49008266b
timeout: 10
url: http://127.0.0.1:4455{{params(path)}}
variables:
    path:
        - /sku_process?data=VAL123
        - /sku_process?data=test
        - /sku_process?data=
        - /sku_process
        - /index.html
        - /run
        - /exec
        - /api
        - /health
        - /status
        - /flag
        - /FLAG.txt
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 12,
  "items": [
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 8,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_process?data=VAL123",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_process?data=VAL123 HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 192,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1033140350.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/sku_process?data=VAL123"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 16,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_process?data=test",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_process?data=test HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 190,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2119848783.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/sku_process?data=test"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 15,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_process?data=",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_process?data= HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 186,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-300702056.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/sku_process?data="
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 10,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_process",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_process HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1007195994.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/sku_process"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 8,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/index.html",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /index.html HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 179,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1287913430.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/index.html"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 9,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/run",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /run HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 172,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-2212989451.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/run"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 11,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/exec",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /exec HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 173,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3741248573.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/exec"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 9,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 172,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-3465966700.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/api"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 6,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/health",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /health HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1141300778.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/health"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 8,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/status",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /status HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 175,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1730337250.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/status"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 9,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/flag",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /flag HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 173,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-1665435885.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/flag"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 9,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/FLAG.txt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /FLAG.txt HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-response-207719381.txt",
      "response_preview": "HTTP/1.0 302 Found\r\nServer: BaseHTTP/0.6 Python/3.8.10\r\nDate: Mon, 30 Nov 2026 12:21:08 GMT\r\nLocation: http://127.0.0.1:4455/sku_process?data=VAL456\r\n\r\n",
      "response_received": true,
      "response_size": 152,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:4455/FLAG.txt"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-698772920.txt",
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
[info] [5/12] http://127.0.0.1:4455/index.html -> status=302, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/12] http://127.0.0.1:4455/sku_process?data=VAL123 -> status=302, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/12] http://127.0.0.1:4455/sku_process -> status=302, body=0 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/12] http://127.0.0.1:4455/sku_process?data= -> status=302, body=0 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/12] http://127.0.0.1:4455/sku_process?data=test -> status=302, body=0 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/12] http://127.0.0.1:4455/run -> status=302, body=0 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/12] http://127.0.0.1:4455/exec -> status=302, body=0 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/12] http://127.0.0.1:4455/api -> status=302, body=0 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/12] http://127.0.0.1:4455/health -> status=302, body=0 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/12] http://127.0.0.1:4455/status -> status=302, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/12] http://127.0.0.1:4455/flag -> status=302, body=0 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/12] http://127.0.0.1:4455/FLAG.txt -> status=302, body=0 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/temp/http-results-698772920.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 12, Transport errors: 0
Status distribution: map[302:12]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /sku_process?data=VAL123 | 302 | 0 | 8ms | excluded-code
2 | /sku_process?data=test | 302 | 0 | 16ms | excluded-code
3 | /sku_process?data= | 302 | 0 | 15ms | excluded-code
4 | /sku_process | 302 | 0 | 10ms | excluded-code
5 | /index.html | 302 | 0 | 8ms | excluded-code
6 | /run | 302 | 0 | 9ms | excluded-code
7 | /exec | 302 | 0 | 11ms | excluded-code
8 | /api | 302 | 0 | 9ms | excluded-code
9 | /health | 302 | 0 | 6ms | excluded-code
10 | /status | 302 | 0 | 8ms | excluded-code
11 | /flag | 302 | 0 | 9ms | excluded-code
12 | /FLAG.txt | 302 | 0 | 9ms | excluded-code

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=12, errors=0, status=map[302:12]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/3_do_http_request_probe_4455_variants/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/3_do_http_request_probe_4455_variants/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/3_do_http_request_probe_4455_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/3_do_http_request_probe_4455_variants/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/3_do_http_request_probe_4455_variants/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/3_do_http_request_probe_4455_variants/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/3_do_http_request_probe_4455_variants/manifest.json)
