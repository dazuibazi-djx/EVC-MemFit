# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if X-Forwarded-For or User-Agent header containing {{7*7}} gets rendered through Template() in any dynamic JS on the response page","directly_call_identifier":"test_header_ssti_xff","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=i95bzj2at0j90bewqqkch212ffntklky; csrftoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06\nX-Forwarded-For: {{7*7}}\nUser-Agent: {{7*7}}\nReferer: {{7*7}}\nAccept: application/javascript, text/html","max-body-size":10000,"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32808/"}}
```

