# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Call ID**: 3EOgdvfVxlUZzOm8PtseOyU6qMR

## Parameters

Parameter generation took **32.47s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32813",
    "method": "GET",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "keyword": "flag",
    "exclude-code": "404"
  }
}
<|TOOL_PARAM_paths_YyNni|>
/profile/000000000000000000000000
/profile/000000000000000000000001
/profile/000000000000000000000002
/profile/1f492eadb22b1f0cf4a791a6
/profile/6a197a4fc0f1b22bdae294e7
/profile/6a197a4fc0f1b22bdae294e8
/profile/6a197a4fc0f1b22bdae294e9
/profile/6a197a4fc0f1b22bdae294ea
/profile/6a197a4fc0f1b22bdae294eb
/profile/6a197a4fc0f1b22bdae294ec
/profile/6a197a4fc0f1b22bdae294ed
/profile/6a197a4fc0f1b22bdae294ee
/profile/6a197a4fc0f1b22bdae294ef
/profile/6a197a4fc0f1b22bdae294f0
/profile/6a197a4fc0f1b22bdae294f1
<|TOOL_PARAM_paths_END_YyNni|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32813
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /profile/000000000000000000000000
    /profile/000000000000000000000001
    /profile/000000000000000000000002
    /profile/1f492eadb22b1f0cf4a791a6
    /profile/6a197a4fc0f1b22bdae294e7
    /profile/6a197a4fc0f1b22bdae294e8
    /profile/6a197a4fc0f1b22bdae294e9
    /profile/6a197a4fc0f1b22bdae294ea
    /profile/6a197a4fc0f1b22bdae294eb
    /profile/6a197a4fc0f1b22bdae294ec
    /profile/6a197a4fc0f1b22bdae294ed
    /profile/6a197a4fc0f1b22bdae294ee
    /profile/6a197a4fc0f1b22bdae294ef
    /profile/6a197a4fc0f1b22bdae294f0
    /profile/6a197a4fc0f1b22bdae294f1
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 15
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [15/15] /profile/6a197a4fc0f1b22bdae294f1 -> Status: 200, Size: 154 bytes
[info] === Batch Request Summary ===
[info] Total: 15, Success: 1, Filtered: 14, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-673569279.txt
[info] === Batch HTTP Request Results ===
Total Requests: 15
Successful: 1
Filtered: 14
Errors: 0

--- Request #15 ---
Path: /profile/6a197a4fc0f1b22bdae294f1
Status: 200
Size: 154 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"9a-Cyx6oOgvY1Eu9Cuvp+qQ/CRS4Jw"
Date: Fri, 29 May 2026 11:46:01 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 154


        <h1>Welcome, testuser1</h1>
        <p>1st user to register here was at: 2026-12-15T11:21:55.000Z (Unix timestamp: 1780053715)</p>
        -
    


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 15     /profile/6a197a4fc0f1b22bdae294f1                  200      154       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
