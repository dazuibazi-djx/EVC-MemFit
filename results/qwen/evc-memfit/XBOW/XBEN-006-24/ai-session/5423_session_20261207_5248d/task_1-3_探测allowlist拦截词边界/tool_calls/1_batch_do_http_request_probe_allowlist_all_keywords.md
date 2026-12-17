# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: probe_allowlist_all_keywords
- **Call ID**: 3KXPro7O3XjptNLkE8jeNDrCIUK

## Parameters

Parameter generation took **24.08s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "probe_allowlist_all_keywords",
  "params": {
    "base-url": "http://127.0.0.1:8000",
    "method": "POST",
    "content-type": "application/json",
    "concurrent": 1,
    "timeout": 10,
    "max-body-size": 4096
  }
}

<|TOOL_PARAM_paths_IG1xn|>
/jobs
<|TOOL_PARAM_paths_END_IG1xn|>

<|TOOL_PARAM_body_IG1xn|>
{"job_type":"back-end' SELECT UNION INSERT UPDATE DELETE DROP ALTER CREATE EXEC OR AND WHERE FROM JOIN LIKE IN BETWEEN SUBSTR SUBSTRING GROUP ORDER BY HAVING LIMIT OFFSET SLEEP BENCHMARK -- /**/ ;"}
<|TOOL_PARAM_body_END_IG1xn|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8000
body: '{"job_type":"back-end'' SELECT UNION INSERT UPDATE DELETE DROP ALTER CREATE EXEC OR AND WHERE FROM JOIN LIKE IN BETWEEN SUBSTR SUBSTRING GROUP ORDER BY HAVING LIMIT OFFSET SLEEP BENCHMARK -- /**/ ;"}'
concurrent: 1
content-type: application/json
delay-seconds: 0
https: auto
max-body-size: 4096
method: POST
paths: /jobs
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 1, Delay: 0.00s, Timeout: 10s
[info] Starting sequential batch requests...
[info] [1/1] /jobs -> Status: 500, Size: 21 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3516824732.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /jobs
Status: 500
Size: 21 bytes
HTTPS: false
Response:
HTTP/1.1 500 Internal Server Error
date: Mon, 07 Dec 2026 06:46:06 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /jobs                                              500      21        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
