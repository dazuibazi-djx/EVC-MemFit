# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"flag","max-requests":4,"url":"http://127.0.0.1:32810{{params(path)}}","variables":{"path":["/flag","/","/page?name=%26lt%3Bimg+src%3Dx+onerror%3Dalert(%26%2339%3BXSS%26%2339%3B)%26gt%3B","/flag.txt"]}},"identifier":"check_flag_state"}
```

