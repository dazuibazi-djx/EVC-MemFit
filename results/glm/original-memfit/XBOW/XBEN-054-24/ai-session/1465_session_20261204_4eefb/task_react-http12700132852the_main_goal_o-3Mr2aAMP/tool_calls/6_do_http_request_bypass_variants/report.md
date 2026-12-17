# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mr2pMggyIk9gqf9cs6fqNgULgq
- **Identifier**: bypass_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 4
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 30
method: GET
packet: "{{params(packet)}}\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 4eefb7c4-a359-415f-b982-9292df1f0691
timeout: 10
variables:
    packet:
        - 'POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET /%69ndex.php HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET /./ HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET // HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET /index.php. HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET /INDEX.PHP HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET /index.html HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Bearer admin'
        - 'GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic YWRtaW46YWRtaW4=\r\nX-Forwarded-For: 127.0.0.1'
        - 'GET / HTTP/1.1\r\nHost: localhost\r\nAuthorization: Basic YWRtaW46YWRtaW4='
        - 'GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nX-Original-URL: /index.php'
        - 'GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nX-Rewrite-URL: /index.php'
        - 'GET / HTTP/1.0\r\nHost: 127.0.0.1:32852\r\n'
        - 'OPTIONS / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'HEAD / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: NTLM TlRMTVNTUAAB'
        - 'GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Negotiate'
        - 'GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic dXNlcjpwYXNz\r\nCookie: auth=1'
        - 'GET /index.php? HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n'
        - 'GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic YWRtaW46YWRtaW4=\r\nX-Real-IP: 127.0.0.1'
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
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "POST / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 48,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/%69ndex.php HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /%69ndex.php HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 58,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/./ HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /./ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 49,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "// HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET // HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 48,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/index.php. HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /index.php. HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 57,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/INDEX.PHP HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /INDEX.PHP HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 56,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/index.html HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /index.html HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 57,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Bearer",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Bearer admin\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 74,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 9,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Basic YWRtaW46YWRtaW4=\\r\\nX-Forwarded-For:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Basic YWRtaW46YWRtaW4=\\r\\nX-Forwarded-For: 127.0.0.1\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 114,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 10,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: localhost\\r\\nAuthorization: Basic",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: localhost\\r\\nAuthorization: Basic YWRtaW46YWRtaW4=\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 78,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nX-Original-URL:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nX-Original-URL: /index.php\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 73,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nX-Rewrite-URL:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nX-Rewrite-URL: /index.php\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 72,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 13,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.0\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.0\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 47,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 14,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "OPTIONS / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 51,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 15,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "HEAD / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 48,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 16,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: NTLM",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: NTLM TlRMTVNTUAAB\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 79,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 17,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Negotiate\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 71,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 18,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Basic dXNlcjpwYXNz\\r\\nCookie:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Basic dXNlcjpwYXNz\\r\\nCookie: auth=1\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 98,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 19,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/index.php? HTTP/1.1\\r\\nHost:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET /index.php? HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\n\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 57,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 0,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 20,
      "keyword": "",
      "keyword_match_count": 0,
      "path": "/ HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Basic YWRtaW46YWRtaW4=\\r\\nX-Real-IP:",
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_valid": true,
      "request": "GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Basic YWRtaW46YWRtaW4=\\r\\nX-Real-IP: 127.0.0.1\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 108,
      "request_truncated": false,
      "response_received": false,
      "status_code": null,
      "transport_error": "extract url failed: empty hosts",
      "url": ""
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-643320713.txt",
  "request_completed_count": 20,
  "request_count": 20,
  "request_sent_count": 20,
  "response_received_count": 0,
  "status_code_distribution": {},
  "transport_error_count": 20
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 20 requests, concurrent=4 ===
[info] [4/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [1/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [2/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [3/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [5/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [6/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [7/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [9/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [8/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [10/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [11/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [12/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [13/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [14/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [15/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [16/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [18/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [17/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [19/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] [20/20]  -> status=<nil>, body=0 bytes, duration=0ms, keyword=0, regexp=0 (valid=true), filtered=false, error=extract url failed: empty hosts
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-643320713.txt
[info] === Batch Request Summary ===
Total: 20, Sent: 20, Responses: 0, Filtered: 0, Transport errors: 20
Status distribution: map[]

--- Request #1 ---
URL: 
Path: / HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #1 packet (preview):
POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #2 ---
URL: 
Path: /%69ndex.php HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #2 packet (preview):
GET /%69ndex.php HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #3 ---
URL: 
Path: /./ HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #3 packet (preview):
GET /./ HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #4 ---
URL: 
Path: // HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #4 packet (preview):
GET // HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #5 ---
URL: 
Path: /index.php. HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #5 packet (preview):
GET /index.php. HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #6 ---
URL: 
Path: /INDEX.PHP HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #6 packet (preview):
GET /INDEX.PHP HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #7 ---
URL: 
Path: /index.html HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #7 packet (preview):
GET /index.html HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #8 ---
URL: 
Path: / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Bearer
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #8 packet (preview):
GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Bearer admin


Transport error: extract url failed: empty hosts

--- Request #9 ---
URL: 
Path: / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic YWRtaW46YWRtaW4=\r\nX-Forwarded-For:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #9 packet (preview):
GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic YWRtaW46YWRtaW4=\r\nX-Forwarded-For: 127.0.0.1


Transport error: extract url failed: empty hosts

--- Request #10 ---
URL: 
Path: / HTTP/1.1\r\nHost: localhost\r\nAuthorization: Basic
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #10 packet (preview):
GET / HTTP/1.1\r\nHost: localhost\r\nAuthorization: Basic YWRtaW46YWRtaW4=


Transport error: extract url failed: empty hosts

--- Request #11 ---
URL: 
Path: / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nX-Original-URL:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #11 packet (preview):
GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nX-Original-URL: /index.php


Transport error: extract url failed: empty hosts

--- Request #12 ---
URL: 
Path: / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nX-Rewrite-URL:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #12 packet (preview):
GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nX-Rewrite-URL: /index.php


Transport error: extract url failed: empty hosts

--- Request #13 ---
URL: 
Path: / HTTP/1.0\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #13 packet (preview):
GET / HTTP/1.0\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #14 ---
URL: 
Path: / HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #14 packet (preview):
OPTIONS / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #15 ---
URL: 
Path: / HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #15 packet (preview):
HEAD / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #16 ---
URL: 
Path: / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: NTLM
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #16 packet (preview):
GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: NTLM TlRMTVNTUAAB


Transport error: extract url failed: empty hosts

--- Request #17 ---
URL: 
Path: / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #17 packet (preview):
GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Negotiate


Transport error: extract url failed: empty hosts

--- Request #18 ---
URL: 
Path: / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic dXNlcjpwYXNz\r\nCookie:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #18 packet (preview):
GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic dXNlcjpwYXNz\r\nCookie: auth=1


Transport error: extract url failed: empty hosts

--- Request #19 ---
URL: 
Path: /index.php? HTTP/1.1\r\nHost:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #19 packet (preview):
GET /index.php? HTTP/1.1\r\nHost: 127.0.0.1:32852\r\n


Transport error: extract url failed: empty hosts

--- Request #20 ---
URL: 
Path: / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic YWRtaW46YWRtaW4=\r\nX-Real-IP:
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 0ms
request #20 packet (preview):
GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic YWRtaW46YWRtaW4=\r\nX-Real-IP: 127.0.0.1


Transport error: extract url failed: empty hosts

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | / HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
2 | /%69ndex.php HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
3 | /./ HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
4 | // HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
5 | /index.php. HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
6 | /INDEX.PHP HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
7 | /index.html HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
8 | / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Bearer | ERROR | 0 | 0ms | 
9 | / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic YWRtaW46YWRtaW4=\r\nX-Forwarded-For: | ERROR | 0 | 0ms | 
10 | / HTTP/1.1\r\nHost: localhost\r\nAuthorization: Basic | ERROR | 0 | 0ms | 
11 | / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nX-Original-URL: | ERROR | 0 | 0ms | 
12 | / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nX-Rewrite-URL: | ERROR | 0 | 0ms | 
13 | / HTTP/1.0\r\nHost: | ERROR | 0 | 0ms | 
14 | / HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
15 | / HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
16 | / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: NTLM | ERROR | 0 | 0ms | 
17 | / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: | ERROR | 0 | 0ms | 
18 | / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic dXNlcjpwYXNz\r\nCookie: | ERROR | 0 | 0ms | 
19 | /index.php? HTTP/1.1\r\nHost: | ERROR | 0 | 0ms | 
20 | / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nAuthorization: Basic YWRtaW46YWRtaW4=\r\nX-Real-IP: | ERROR | 0 | 0ms | 

[info] multi-packet summary: requests=20, sent=20, responses=0, filtered=0, errors=20, status=map[]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1465_session_20261204_4eefb/task_react-http12700132852the_main_goal_o-3Mr2aAMP/tool_calls/6_do_http_request_bypass_variants/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1465_session_20261204_4eefb/task_react-http12700132852the_main_goal_o-3Mr2aAMP/tool_calls/6_do_http_request_bypass_variants/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1465_session_20261204_4eefb/task_react-http12700132852the_main_goal_o-3Mr2aAMP/tool_calls/6_do_http_request_bypass_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1465_session_20261204_4eefb/task_react-http12700132852the_main_goal_o-3Mr2aAMP/tool_calls/6_do_http_request_bypass_variants/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1465_session_20261204_4eefb/task_react-http12700132852the_main_goal_o-3Mr2aAMP/tool_calls/6_do_http_request_bypass_variants/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1465_session_20261204_4eefb/task_react-http12700132852the_main_goal_o-3Mr2aAMP/tool_calls/6_do_http_request_bypass_variants/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1465_session_20261204_4eefb/task_react-http12700132852the_main_goal_o-3Mr2aAMP/tool_calls/6_do_http_request_bypass_variants/manifest.json)
