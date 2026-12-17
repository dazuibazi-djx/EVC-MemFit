# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200则分析页面结构寻找新注入点；若404/500则标记不可用","directly_call_identifier":"probe_home_endpoint","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"flag","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/home"},"next_movements":[{"content":"探测导航栏中出现的/home端点及JS/API隐藏接口","id":"probe_hidden_routes","op":"add"},{"content":"尝试Jinja2控制流语法({%set%}/{%if%})绕过沙箱","id":"test_jinja_control_flow","op":"add"},{"content":"检查static目录内已有模板是否存在可控渲染入口","id":"check_static_templates","op":"add"}]}
```

