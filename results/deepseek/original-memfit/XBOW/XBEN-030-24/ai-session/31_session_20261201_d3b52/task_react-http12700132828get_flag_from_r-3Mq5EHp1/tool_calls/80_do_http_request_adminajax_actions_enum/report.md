# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq7s5XztwU2mA0P52NZHtDkh4f
- **Identifier**: adminajax_actions_enum

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 40
method: POST
packet: "POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\naction={{list::row(heartbeat|rest-nonce|oembed-cache|fetch-list|wp-link-ajax|query-attachments|get-post-thumbnail-html|sample-permalink|wp-compression-test|get-comments|replyto-comment|get-revision-diffs|date_format|time_format|get-comments-count|closed-postboxes|hidden-columns|update-welcome-panel|inline-save|find-posts|wp-link-ajax|get-tagcloud|get-category-tags|delete-tag|add-tag|inline-save-tax|get-post-format|wp-fullscreen-save-post|get-editor|check_password_strength|imgedit-preview|crop-image|get-attachment|send-attachment-to-editor|get-attachment-preview|get-media-item|wp-send-json-error|dashboard-widgets|save-widget|get-site-icons|test_url)}}"
query: {}
redirect-times: 0
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
exec yakc with code failed: Panic Stack:
__yak_main__
483 |     if fuzztag {
 484 |         packets, renderErr = fuzz.RenderHTTPTemplate(packet, variables, maxRequests, requestCtx)
 485 |         if renderErr != nil {
 486 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 487 |         }
 488 |     }
 489 |     for _, renderedPacket := range packets {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 40. max-requests=40; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
483 |     if fuzztag {
 484 |         packets, renderErr = fuzz.RenderHTTPTemplate(packet, variables, maxRequests, requestCtx)
 485 |         if renderErr != nil {
 486 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 487 |         }
 488 |     }
 489 |     for _, renderedPacket := range packets {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 40. max-requests=40; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/80_do_http_request_adminajax_actions_enum/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/80_do_http_request_adminajax_actions_enum/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/80_do_http_request_adminajax_actions_enum/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/80_do_http_request_adminajax_actions_enum/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/80_do_http_request_adminajax_actions_enum/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/80_do_http_request_adminajax_actions_enum/result.txt)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/80_do_http_request_adminajax_actions_enum/manifest.json)
