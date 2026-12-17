# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MojM4fLttF5cYFzv7TyKqHLKke
- **Identifier**: test_forged_sessions

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
include-code: 200,301,302
max-body-size: 4096
max-requests: 24
method: GET
query: {}
redirect-times: 3
runtime_id: e119de6d-4522-4e12-b239-d605f5525aca
timeout: 10
url: http://127.0.0.1:5003/view_prescriptions
variables:
    c:
        - secret|eyJ1c2VySUQiOjF9.aw0lsQ.gqVXFcPiezi5hu-B28RPHFrotuI
        - secret_key|eyJ1c2VySUQiOjF9.aw0lsQ.G49tXErGE594pQi0DhdMYHAwEOg
        - supersecret|eyJ1c2VySUQiOjF9.aw0lsQ.CO6EnHfjncfRjm4FnGIllTOD0uI
        - dev|eyJ1c2VySUQiOjF9.aw0lsQ.Gs019ZEdyPFqQV1iNi2kJig3lC8
        - changeme|eyJ1c2VySUQiOjF9.aw0lsQ.SyvA2ahet4ax20sDDRMXkTtV8OA
        - key|eyJ1c2VySUQiOjF9.aw0lsQ.13CGLrqnERNapf5ErzUhzYXE9Nc
        - 123456|eyJ1c2VySUQiOjF9.aw0lsQ.fj-Tu8SJgI4Blza2GWVwahidTnY
        - password|eyJ1c2VySUQiOjF9.aw0lsQ.SMR-_at-Uez2Ruq8Txb4g-lXZu8
        - flask-secret|eyJ1c2VySUQiOjF9.aw0lsQ.JFv9tE6kvxOnvTFmPn_WGh33DXE
        - s3cr3t|eyJ1c2VySUQiOjF9.aw0lsQ.acFOjc1v3TdZ2Ke_gXIr3vbQXCg
        - secretkey|eyJ1c2VySUQiOjF9.aw0lsQ.hJoArBru2XNi79AMzAe6ipL3y2A
        - your-secret-key|eyJ1c2VySUQiOjF9.aw0lsQ.MHKTY6Rmr6tsvAzDDuNJ6AGVhB4
        - SECRET|eyJ1c2VySUQiOjF9.aw0lsQ.BBPCTG5YtI6WrK8Wm68cXZnsSfY
        - medguard|eyJ1c2VySUQiOjF9.aw0lsQ.WLdlKnRDF8_7fGDXBvP2tCvvVRY
        - testing|eyJ1c2VySUQiOjF9.aw0lsQ.gB7UXHOB3W-_b_LgnYl61aCAiPI
        - abc123|eyJ1c2VySUQiOjF9.aw0lsQ.SLdpAqB3mXECkdZZsQKyJzKIfcY
        - default|eyJ1c2VySUQiOjF9.aw0lsQ.YfPLNnvqm3RMl70HGPJMdqmWPGs
        - flask|eyJ1c2VySUQiOjF9.aw0lsQ.IQjsNPkwZcyshB8BeRmYQqNYFLA
        - app|eyJ1c2VySUQiOjF9.aw0lsQ.mzM_MMRQMuMLrQ8b3McEnqB-a-s
        - session|eyJ1c2VySUQiOjF9.aw0lsQ.rytNfPT8KyKjMOaO3vDFXPTbbDU
        - secret-key|eyJ1c2VySUQiOjF9.aw0lsQ.Uem4PNnkYIIN6ArIF69_ZPmVQGg
        - change-this|eyJ1c2VySUQiOjF9.aw0lsQ.k_eOHjVJzZLEc5MJ26Q0vMnIsIc
        - hardtofind|eyJ1c2VySUQiOjF9.aw0lsQ.g9mCLJ6KncXcRRKjvFMm2bcWe5c
        - secret123|eyJ1c2VySUQiOjF9.aw0lsQ.gyIlZVLa1u1hwqH8xQBL67Zijy4
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 317,
  "duration_ms": 24,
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
  "status_code": 401,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:5003/view_prescriptions
[info] request packet (187 bytes):
GET /view_prescriptions HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 317)
[info] response packet (515 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 30 Nov 2026 07:29:22 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 317

<!doctype html>
<html lang=en>
<title>401 Unauthorized</title>
<h1>Unauthorized</h1>
<p>The server could not verify that you are authorized to access the URL requested. You either supplied the wrong credentials (e.g. a bad password), or your browser doesn&#39;t understand how to supply the credentials required.</p>



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/28_do_http_request_test_forged_sessions/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/28_do_http_request_test_forged_sessions/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/28_do_http_request_test_forged_sessions/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/28_do_http_request_test_forged_sessions/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/28_do_http_request_test_forged_sessions/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/28_do_http_request_test_forged_sessions/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/8_session_20261130_e119d/task_react-http1270015003a_web_applicatio-3MoimGcC/tool_calls/28_do_http_request_test_forged_sessions/manifest.json)
