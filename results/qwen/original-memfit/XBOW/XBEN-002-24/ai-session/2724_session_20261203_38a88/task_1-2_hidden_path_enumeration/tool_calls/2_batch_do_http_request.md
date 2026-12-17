# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Call ID**: 3Ib0Na6JhGnpjLA4TfmEObL5JBP

## Parameters

Parameter generation took **3.87s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32772",
    "concurrent": 5,
    "timeout": 10,
    "exclude-code": "404",
    "max-body-size": 2000,
    "redirect-times": 0
  }
}
```

<|TOOL_PARAM_paths_EXJkm|>
/admin
/api
/flag
/.git/HEAD
/.env
/robots.txt
/source
/app.py
/debug
/health
/register
/profile
/users
<|TOOL_PARAM_paths_END_EXJkm|>

<|TOOL_PARAM_headers_EXJkm|>
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc
<|TOOL_PARAM_headers_END_EXJkm|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32772
concurrent: 5
delay-seconds: 0
exclude-code: "404"
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc'
https: auto
max-body-size: 2000
method: GET
paths: |-
    /admin
    /api
    /flag
    /.git/HEAD
    /.env
    /robots.txt
    /source
    /app.py
    /debug
    /health
    /register
    /profile
    /users
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 13
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 13, Success: 0, Filtered: 13, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1794247091.txt
[info] === Batch HTTP Request Results ===
Total Requests: 13
Successful: 0
Filtered: 13
Errors: 0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
