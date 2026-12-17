# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-781dd2c2c358d8f122c18160
- **Identifier**: post_name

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
method: GET
packet: "POST /page HTTP/1.1\r\nHost: 127.0.0.1:32960\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 10\r\n\r\nname=hello"
query: {}
redirect-times: 3
runtime_id: 58ef5a12-84a0-4fca-a345-a0307d2ddb21
save-packet: true
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 178,
  "duration_ms": 13,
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
  "status_code": 405,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:32960/page
[info] request packet (125 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:32960
Content-Type: application/x-www-form-urlencoded
Content-Length: 10

name=hello
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] request packet [size:125], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-request-1538279841.txt
[info] response packet [size:376] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-response-1182755041.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 01 Dec 2026 08:51:25 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/16_do_http_request_post_name/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/16_do_http_request_post_name/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/16_do_http_request_post_name/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/16_do_http_request_post_name/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/16_do_http_request_post_name/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/16_do_http_request_post_name/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/16_do_http_request_post_name/manifest.json)
