# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, expect 200 on /page paths and / /page, 404 on hidden paths, search for flag{ or CTF{ patterns","directly_call_identifier":"flag_check_multi_paths_fixed","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32851","concurrent":5,"max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"flag|CTF|XSS|answer|hidden|comment","timeout":10}}
```

