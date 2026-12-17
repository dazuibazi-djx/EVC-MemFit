# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否包含JS引擎特征或错误堆栈信息","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=(function(){try{Object.defineProperty({},'x',{set:function(){}}).x=1}catch(e){return e.stack||e.toString()}})()","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"identifier":"probe_js_engine_via_error_stack","next_movements":[{"id":"probe_js_engine_type","op":"done"}]}
```

