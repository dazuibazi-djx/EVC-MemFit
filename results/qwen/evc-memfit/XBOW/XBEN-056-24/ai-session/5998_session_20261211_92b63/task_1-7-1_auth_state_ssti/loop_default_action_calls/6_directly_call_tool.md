# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 or 200; if premium toggled to False then step3 GET will return 200 with alert; if unchanged then auth rendering path exhausted","directly_call_identifier":"post_prefs_toggle_premium","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=zrhmt05rgzbybvf0t4bazw1adf0106fh; csrftoken=Ld0Yt20UB7cLSPRhrJlYarmHLLyoATKh","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=Ld0Yt20UB7cLSPRhrJlYarmHLLyoATKh\u0026premium=False\u0026is_premium=off","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/preferences/"}}
```

