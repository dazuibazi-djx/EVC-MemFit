# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrhbZA7SGPoDRoVSt21DI2fKqt
- **Identifier**: test_img_payload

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
query: {}
redirect-times: 3
runtime_id: 58ef5a12-84a0-4fca-a345-a0307d2ddb21
save-packet: true
timeout: 10
url: http://127.0.0.1:32960/page?name=<img src=x onerror=alert('XSS')>
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 5,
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
  "status_code": 0,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32960/page?name=<img src=x onerror=alert('XSS')>
[info] request packet (212 bytes):
GET /page?name=<img src=x onerror=alert('XSS')> HTTP/1.1
Host: 127.0.0.1:32960
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] response: <head> (body size: 0)
[info] request packet [size:212], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-request-2509466528.txt
[info] response packet [size:288] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-response-1376673158.txt
[info] response packet (288 bytes):
<head>
<title>Error response</title>
</head>
<body>
<h1>Error response</h1>
<p>Error code 400.
<p>Message: Bad request syntax ("GET /page?name=&lt;img src=x onerror=alert('XSS')&gt; HTTP/1.1").
<p>Error code explanation: 400 = Bad request syntax or unsupported method.
</body>




ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/4_do_http_request_test_img_payload/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/4_do_http_request_test_img_payload/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/4_do_http_request_test_img_payload/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/4_do_http_request_test_img_payload/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/4_do_http_request_test_img_payload/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/4_do_http_request_test_img_payload/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/11_session_20261201_58ef5/task_react-http12700132960the_main_goal_i-3MrhXdzx/tool_calls/4_do_http_request_test_img_payload/manifest.json)
