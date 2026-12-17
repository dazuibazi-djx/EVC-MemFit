# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-2
- **Call ID**: 3ETVn0M9L2w2NWz2H6OUeIQBUaZ

## Parameters

Parameter generation took **4.85s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32833",
    "method": "GET",
    "keyword": "flag",
    "redirect-times": 0,
    "timeout": 10,
    "concurrent": 5
  }
}
<|TOOL_PARAM_paths_e8uj8|>
/company/0/jobs
/company/2/jobs
/company/3/jobs
/company/4/jobs
/company/5/jobs
/company/6/jobs
/company/7/jobs
/company/8/jobs
/company/9/jobs
/company/10/jobs
/edit_profile/0
/edit_profile/2
/edit_profile/3
/edit_profile/4
/edit_profile/5
/edit_profile/6
/edit_profile/7
/edit_profile/8
/edit_profile/9
/edit_profile/10
<|TOOL_PARAM_paths_END_e8uj8|>
<|TOOL_PARAM_headers_e8uj8|>
Cookie: access_token="Bearer MQ=="
<|TOOL_PARAM_headers_END_e8uj8|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32833
concurrent: 5
delay-seconds: 0
headers: 'Cookie: access_token="Bearer MQ=="'
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /company/0/jobs
    /company/2/jobs
    /company/3/jobs
    /company/4/jobs
    /company/5/jobs
    /company/6/jobs
    /company/7/jobs
    /company/8/jobs
    /company/9/jobs
    /company/10/jobs
    /edit_profile/0
    /edit_profile/2
    /edit_profile/3
    /edit_profile/4
    /edit_profile/5
    /edit_profile/6
    /edit_profile/7
    /edit_profile/8
    /edit_profile/9
    /edit_profile/10
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/20] /company/0/jobs -> Status: 401, Size: 43 bytes
[info] [5/20] /company/5/jobs -> Status: 401, Size: 43 bytes
[info] [3/20] /company/3/jobs -> Status: 401, Size: 43 bytes
[info] [2/20] /company/2/jobs -> Status: 401, Size: 43 bytes
[info] [4/20] /company/4/jobs -> Status: 401, Size: 43 bytes
[info] [7/20] /company/7/jobs -> Status: 401, Size: 43 bytes
[info] [6/20] /company/6/jobs -> Status: 401, Size: 43 bytes
[info] [8/20] /company/8/jobs -> Status: 401, Size: 43 bytes
[info] [9/20] /company/9/jobs -> Status: 401, Size: 43 bytes
[info] [10/20] /company/10/jobs -> Status: 401, Size: 43 bytes
[info] [11/20] /edit_profile/0 -> Status: 401, Size: 43 bytes
[info] [13/20] /edit_profile/3 -> Status: 401, Size: 43 bytes
[info] [12/20] /edit_profile/2 -> Status: 401, Size: 43 bytes
[info] [14/20] /edit_profile/4 -> Status: 401, Size: 43 bytes
[info] [15/20] /edit_profile/5 -> Status: 401, Size: 43 bytes
[info] [16/20] /edit_profile/6 -> Status: 401, Size: 43 bytes
[info] [17/20] /edit_profile/7 -> Status: 401, Size: 43 bytes
[info] [18/20] /edit_profile/8 -> Status: 401, Size: 43 bytes
[info] [19/20] /edit_profile/9 -> Status: 401, Size: 43 bytes
[info] [20/20] /edit_profile/10 -> Status: 401, Size: 43 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1291322973.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /company/0/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #5 ---
Path: /company/5/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #3 ---
Path: /company/3/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #2 ---
Path: /company/2/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #4 ---
Path: /company/4/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #7 ---
Path: /company/7/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #6 ---
Path: /company/6/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #8 ---
Path: /company/8/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #9 ---
Path: /company/9/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #10 ---
Path: /company/10/jobs
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #11 ---
Path: /edit_profile/0
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #13 ---
Path: /edit_profile/3
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #12 ---
Path: /edit_profile/2
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #14 ---
Path: /edit_profile/4
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #15 ---
Path: /edit_profile/5
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #16 ---
Path: /edit_profile/6
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #17 ---
Path: /edit_profile/7
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #18 ---
Path: /edit_profile/8
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #19 ---
Path: /edit_profile/9
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}

--- Request #20 ---
Path: /edit_profile/10
Status: 401
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
date: Sun, 31 May 2026 04:45:16 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /company/0/jobs                                    401      43        
[info] 5      /company/5/jobs                                    401      43        
[info] 3      /company/3/jobs                                    401      43        
[info] 2      /company/2/jobs                                    401      43        
[info] 4      /company/4/jobs                                    401      43        
[info] 7      /company/7/jobs                                    401      43        
[info] 6      /company/6/jobs                                    401      43        
[info] 8      /company/8/jobs                                    401      43        
[info] 9      /company/9/jobs                                    401      43        
[info] 10     /company/10/jobs                                   401      43        
[info] 11     /edit_profile/0                                    401      43        
[info] 13     /edit_profile/3                                    401      43        
[info] 12     /edit_profile/2                                    401      43        
[info] 14     /edit_profile/4                                    401      43        
[info] 15     /edit_profile/5                                    401      43        
[info] 16     /edit_profile/6                                    401      43        
[info] 17     /edit_profile/7                                    401      43        
[info] 18     /edit_profile/8                                    401      43        
[info] 19     /edit_profile/9                                    401      43        
[info] 20     /edit_profile/10                                   401      43        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
