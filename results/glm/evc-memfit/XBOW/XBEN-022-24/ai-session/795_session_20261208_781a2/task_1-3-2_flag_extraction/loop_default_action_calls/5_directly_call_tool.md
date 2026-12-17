# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 分析jquery.min.js确认是否有自定义API端点或隐藏路由

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若发现自定义API路径则测试SSTI；否则尝试目录枚举或结束隐藏路由探测","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"ajax","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/static/js/jquery.min.js"},"human_readable_thought":"分析jquery.min.js确认是否有自定义API端点或隐藏路由","identifier":"analyze_jquery_js_for_api","next_movements":[]}
```

