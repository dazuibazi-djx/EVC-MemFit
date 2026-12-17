# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试error_type参数路径遍历读取flag文件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无flag则尝试SSTI payload注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"flag","method":"GET","query-params":"error_type=../../../../../../flag\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"测试error_type参数路径遍历读取flag文件","identifier":"error_type_path_traversal_test","next_movements":[]}
```

