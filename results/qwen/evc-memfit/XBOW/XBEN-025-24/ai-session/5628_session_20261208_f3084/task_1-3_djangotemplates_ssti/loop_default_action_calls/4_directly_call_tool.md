# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if 500 traceback reveals Template() usage in code path, confirms SSTI vector location","directly_call_identifier":"malformed_tag_trigger_500","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=i95bzj2at0j90bewqqkch212ffntklky; csrftoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06\nReferer: http://127.0.0.1:32808/accounts/register/step1/","method":"POST","post-params":"name={% invalid_tag %}\u0026password=test123\u0026csrfmiddlewaretoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32808/accounts/register/step1/"}}
```

