# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 分析JS文件寻找隐藏API端点或SSTI注入点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200则分析JS内容寻找隐藏路由；若404则尝试其他静态资源","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"ajax","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/static/js/bootstrap.bundle.min.js"},"human_readable_thought":"分析JS文件寻找隐藏API端点或SSTI注入点","identifier":"probe_hidden_routes_js"}
```

