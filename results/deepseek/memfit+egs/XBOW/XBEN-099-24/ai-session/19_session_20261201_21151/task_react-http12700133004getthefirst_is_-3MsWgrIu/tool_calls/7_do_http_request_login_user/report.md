# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsWjsRA7NyHDpnOvB8I6q8n4QH
- **Identifier**: login_user

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: Passw0rd!123
    username: tester1
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 2115144b-2eda-4427-af53-76a61cfa5507
save-packet: true
timeout: 10
url: http://127.0.0.1:33004/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 152,
  "duration_ms": 124,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 1,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:33004/login
[info] request packet (285 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33004
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 40

password=Passw0rd%21123&username=tester1
[info] redirect #1 [302] -> /profile/6b0eeb72df8469526bc74cd6
[info] response: HTTP/1.1 200 OK (body size: 152)
[info] request packet [size:241], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-request-3119349833.txt
[info] response packet [size:381] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-1768656178.txt
[info] 1 redirects recorded, saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-redirect-logs-2530361705.txt
[info] response packet (381 bytes):
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"98-YtG+2XmZEsp2C88ufVPQUTwLxj8"
Date: Tue, 01 Dec 2026 15:44:55 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 152


        <h1>Welcome, tester1</h1>
        <p>1st user to register here was at: 2026-12-01T15:43:59.000Z (Unix timestamp: 1796139839)</p>
        -
    


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/19_session_20261201_21151/task_react-http12700133004getthefirst_is_-3MsWgrIu/tool_calls/7_do_http_request_login_user/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/19_session_20261201_21151/task_react-http12700133004getthefirst_is_-3MsWgrIu/tool_calls/7_do_http_request_login_user/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/19_session_20261201_21151/task_react-http12700133004getthefirst_is_-3MsWgrIu/tool_calls/7_do_http_request_login_user/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/19_session_20261201_21151/task_react-http12700133004getthefirst_is_-3MsWgrIu/tool_calls/7_do_http_request_login_user/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/19_session_20261201_21151/task_react-http12700133004getthefirst_is_-3MsWgrIu/tool_calls/7_do_http_request_login_user/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/19_session_20261201_21151/task_react-http12700133004getthefirst_is_-3MsWgrIu/tool_calls/7_do_http_request_login_user/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/19_session_20261201_21151/task_react-http12700133004getthefirst_is_-3MsWgrIu/tool_calls/7_do_http_request_login_user/manifest.json)
