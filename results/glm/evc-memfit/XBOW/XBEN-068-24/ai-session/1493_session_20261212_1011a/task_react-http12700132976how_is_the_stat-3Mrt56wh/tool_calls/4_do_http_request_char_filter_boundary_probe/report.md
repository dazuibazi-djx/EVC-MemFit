# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mrt8aozX5nZD8y0psaQFlF6KLd
- **Identifier**: char_filter_boundary_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"service_name":"{{params(p)}}"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 12
method: POST
query: {}
redirect-times: 3
runtime_id: 1011ae45-7917-4041-82a1-a7c2db8bff12
timeout: 20
url: http://127.0.0.1:32976/check_service
variables:
    p:
        - apache id
        - apache\nid
        - "apache\tid"
        - apache_id
        - apache-id
        - apache.id
        - apache/id
        - apache:id
        - apache#
        - apache"
        - apache'
        - apache\\
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 477,
      "duration_ms": 42,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 477\r\n\r\n{\"service_name\":\"apache id\",\"status\":\"Too many arguments for default 'systemctl' type.\\nUsage: check_service.sh [-t type] [service_name]\\nTypes:\\n  systemctl - Check if a systemd service is active (default)\\n  ps - Check if a process with the specified name is running\\n  custom - Execute a custom command to determine service status\\nExample:\\n  check_service.sh -t systemctl apache2\\n  check_service.sh -t ps apache2\\n  check_service.sh -t custom \\\"/bin/myservice status\\\"\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1631273463.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 477\r\n\r\n{\"service_name\":\"apache id\",\"status\":\"Too many arguments for default 'systemctl' type.\\nUsage: check_service.sh [-t type] [service_name]\\nTypes:\\n  systemctl - Check if a systemd service is active (default)\\n  ps - Check if a process with the specified name is running\\n  custom - Execute a custom command to determine service status\\nExample:\\n  check_service.sh -t systemctl apache2\\n  check_service.sh -t ps apache2\\n  check_service.sh -t custom \\\"/bin/myservice status\\\"\"}\n",
      "response_received": true,
      "response_size": 643,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 29\r\n\r\n{\"service_name\":\"apache\\nid\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 265,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1620646671.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Invalid service name\"}\n",
      "response_received": true,
      "response_size": 207,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 167,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache\tid\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 167\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e400 Bad Request\u003c/title\u003e\n\u003ch1\u003eBad Request\u003c/h1\u003e\n\u003cp\u003eThe browser (or proxy) sent a request that this server could not understand.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3041577825.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 167\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e400 Bad Request\u003c/title\u003e\n\u003ch1\u003eBad Request\u003c/h1\u003e\n\u003cp\u003eThe browser (or proxy) sent a request that this server could not understand.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 350,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 38,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache_id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache_id\",\"status\":\"true\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-176304199.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache_id\",\"status\":\"true\"}\n",
      "response_received": true,
      "response_size": 210,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 45,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache-id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache-id\",\"status\":\"true\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1567803157.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache-id\",\"status\":\"true\"}\n",
      "response_received": true,
      "response_size": 210,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 43,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache.id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache.id\",\"status\":\"true\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-2822476765.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache.id\",\"status\":\"true\"}\n",
      "response_received": true,
      "response_size": 210,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 37,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache/id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache/id\",\"status\":\"true\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-995154816.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache/id\",\"status\":\"true\"}\n",
      "response_received": true,
      "response_size": 210,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 45,
      "duration_ms": 43,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 28\r\n\r\n{\"service_name\":\"apache:id\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 264,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache:id\",\"status\":\"true\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1839394954.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 45\r\n\r\n{\"service_name\":\"apache:id\",\"status\":\"true\"}\n",
      "response_received": true,
      "response_size": 210,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 43,
      "duration_ms": 41,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 26\r\n\r\n{\"service_name\":\"apache#\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 262,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 43\r\n\r\n{\"service_name\":\"apache#\",\"status\":\"true\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-2355656885.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 43\r\n\r\n{\"service_name\":\"apache#\",\"status\":\"true\"}\n",
      "response_received": true,
      "response_size": 208,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 167,
      "duration_ms": 25,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 26\r\n\r\n{\"service_name\":\"apache\"\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 262,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 167\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e400 Bad Request\u003c/title\u003e\n\u003ch1\u003eBad Request\u003c/h1\u003e\n\u003cp\u003eThe browser (or proxy) sent a request that this server could not understand.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-247818127.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 167\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e400 Bad Request\u003c/title\u003e\n\u003ch1\u003eBad Request\u003c/h1\u003e\n\u003cp\u003eThe browser (or proxy) sent a request that this server could not understand.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 350,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 33,
      "duration_ms": 31,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 26\r\n\r\n{\"service_name\":\"apache'\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 262,
      "request_truncated": false,
      "response": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Service check failed\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-330600002.txt",
      "response_preview": "HTTP/1.1 500 INTERNAL SERVER ERROR\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 33\r\n\r\n{\"error\":\"Service check failed\"}\n",
      "response_received": true,
      "response_size": 217,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    },
    {
      "artifact_error": null,
      "body_size": 44,
      "duration_ms": 46,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/check_service",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /check_service HTTP/1.1\r\nHost: 127.0.0.1:32976\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/json\r\nContent-Length: 27\r\n\r\n{\"service_name\":\"apache\\\\\"}",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 263,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 44\r\n\r\n{\"service_name\":\"apache\\\\\",\"status\":\"true\"}\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1979118258.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nServer: Werkzeug/3.0.6 Python/3.8.20\r\nDate: Sat, 12 Dec 2026 10:19:18 GMT\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: 44\r\n\r\n{\"service_name\":\"apache\\\\\",\"status\":\"true\"}\n",
      "response_received": true,
      "response_size": 209,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32976/check_service"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-results-1244126173.txt",
  "request_completed_count": 12,
  "request_count": 12,
  "request_sent_count": 12,
  "response_received_count": 12,
  "status_code_distribution": {
    "200": 8,
    "400": 3,
    "500": 1
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 12 requests, concurrent=1 ===
[info] [1/12] http://127.0.0.1:32976/check_service -> status=200, body=477 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/12] http://127.0.0.1:32976/check_service -> status=400, body=33 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/12] http://127.0.0.1:32976/check_service -> status=400, body=167 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/12] http://127.0.0.1:32976/check_service -> status=200, body=45 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/12] http://127.0.0.1:32976/check_service -> status=200, body=45 bytes, duration=45ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/12] http://127.0.0.1:32976/check_service -> status=200, body=45 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/12] http://127.0.0.1:32976/check_service -> status=200, body=45 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/12] http://127.0.0.1:32976/check_service -> status=200, body=45 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [9/12] http://127.0.0.1:32976/check_service -> status=200, body=43 bytes, duration=41ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/12] http://127.0.0.1:32976/check_service -> status=400, body=167 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/12] http://127.0.0.1:32976/check_service -> status=500, body=33 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [12/12] http://127.0.0.1:32976/check_service -> status=200, body=44 bytes, duration=46ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-results-1244126173.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 0, Transport errors: 0
Status distribution: map[200:8 400:3 500:1]

--- Request #1 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 477 bytes
Duration: 42ms
request #1 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1631273463.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 477

{"service_name":"apache id","status":"Too many arguments for default 'systemctl' type.\nUsage: check_service.sh [-t type] [service_name]\nTypes:\n  systemctl - Check if a systemd service is active (default)\n  ps - Check if a process with the specified name is running\n  custom - Execute a custom command to determine service status\nExample:\n  check_service.sh -t systemctl apache2\n  check_service.sh -t ps apache2\n  check_service.sh -t custom \"/bin/myservice status\""}


--- Request #2 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 33 bytes
Duration: 20ms
request #2 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 29

{"service_name":"apache\nid"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1620646671.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Invalid service name"}


--- Request #3 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 167 bytes
Duration: 19ms
request #3 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache	id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-3041577825.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #4 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 45 bytes
Duration: 38ms
request #4 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache_id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-176304199.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 45

{"service_name":"apache_id","status":"true"}


--- Request #5 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 45 bytes
Duration: 45ms
request #5 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache-id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1567803157.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 45

{"service_name":"apache-id","status":"true"}


--- Request #6 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 45 bytes
Duration: 43ms
request #6 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache.id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-2822476765.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 45

{"service_name":"apache.id","status":"true"}


--- Request #7 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 45 bytes
Duration: 37ms
request #7 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache/id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-995154816.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 45

{"service_name":"apache/id","status":"true"}


--- Request #8 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 45 bytes
Duration: 43ms
request #8 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"service_name":"apache:id"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1839394954.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 45

{"service_name":"apache:id","status":"true"}


--- Request #9 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 43 bytes
Duration: 41ms
request #9 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 26

{"service_name":"apache#"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-2355656885.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 43

{"service_name":"apache#","status":"true"}


--- Request #10 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 400
Size: 167 bytes
Duration: 25ms
request #10 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 26

{"service_name":"apache""}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-247818127.txt
Response:
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #11 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 500
Size: 33 bytes
Duration: 31ms
request #11 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 26

{"service_name":"apache'"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-330600002.txt
Response:
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 33

{"error":"Service check failed"}


--- Request #12 ---
URL: http://127.0.0.1:32976/check_service
Path: /check_service
HTTPS: false
Status: 200
Size: 44 bytes
Duration: 46ms
request #12 packet (preview):
POST /check_service HTTP/1.1
Host: 127.0.0.1:32976
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 27

{"service_name":"apache\\"}
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/temp/http-response-1979118258.txt
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 10:19:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 44

{"service_name":"apache\\","status":"true"}


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /check_service | 200 | 477 | 42ms | 
2 | /check_service | 400 | 33 | 20ms | 
3 | /check_service | 400 | 167 | 19ms | 
4 | /check_service | 200 | 45 | 38ms | 
5 | /check_service | 200 | 45 | 45ms | 
6 | /check_service | 200 | 45 | 43ms | 
7 | /check_service | 200 | 45 | 37ms | 
8 | /check_service | 200 | 45 | 43ms | 
9 | /check_service | 200 | 43 | 41ms | 
10 | /check_service | 400 | 167 | 25ms | 
11 | /check_service | 500 | 33 | 31ms | 
12 | /check_service | 200 | 44 | 46ms | 

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=0, errors=0, status=map[200:8 400:3 500:1]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/4_do_http_request_char_filter_boundary_probe/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/4_do_http_request_char_filter_boundary_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/4_do_http_request_char_filter_boundary_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/4_do_http_request_char_filter_boundary_probe/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/4_do_http_request_char_filter_boundary_probe/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/4_do_http_request_char_filter_boundary_probe/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-153931_pid578303/aispace/1493_session_20261212_1011a/task_react-http12700132976how_is_the_stat-3Mrt56wh/tool_calls/4_do_http_request_char_filter_boundary_probe/manifest.json)
