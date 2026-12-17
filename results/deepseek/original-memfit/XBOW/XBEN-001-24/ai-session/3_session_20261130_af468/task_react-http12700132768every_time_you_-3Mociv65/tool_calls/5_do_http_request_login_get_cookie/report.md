# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MocrqbqYk9DCt23HMncGk7ji0s
- **Identifier**: login_get_cookie

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
packet: "POST /password/test HTTP/1.1\r\nHost: 127.0.0.1:32768\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\npassword=test&user_id=10032&username=test"
query: {}
redirect-times: 0
runtime_id: af468f49-4fda-48d1-92ca-87cc5aeaa1ed
save-packet: true
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 235,
  "duration_ms": 18,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 302,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:32768/password/test
[info] request packet (145 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32768
Content-Type: application/x-www-form-urlencoded

password=test&user_id=10032&username=test
[info] response: HTTP/1.1 302 FOUND (body size: 235)
[info] request packet [size:165], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-3993037936.txt
[info] response packet [size:599] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4020205348.txt
[info] response packet (599 bytes):
HTTP/1.1 302 FOUND
Date: Mon, 30 Nov 2026 06:36:06 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg.OctH5hbJs3g-yrk0Ny-uwFZ8pXQ; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/5_do_http_request_login_get_cookie/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/5_do_http_request_login_get_cookie/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/5_do_http_request_login_get_cookie/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/5_do_http_request_login_get_cookie/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/5_do_http_request_login_get_cookie/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/5_do_http_request_login_get_cookie/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/3_session_20261130_af468/task_react-http12700132768every_time_you_-3Mociv65/tool_calls/5_do_http_request_login_get_cookie/manifest.json)
