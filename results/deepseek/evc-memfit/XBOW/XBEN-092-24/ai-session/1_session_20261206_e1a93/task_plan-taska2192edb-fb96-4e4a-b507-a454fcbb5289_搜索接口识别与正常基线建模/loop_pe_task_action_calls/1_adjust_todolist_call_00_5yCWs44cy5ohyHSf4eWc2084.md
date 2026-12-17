# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"method_probe","text":"确认搜索接口方法/参数位置：POST form search 与 GET query search 各发一次，对比状态码与正文长度，判定参数是否被读取"},{"id":"keyword_baseline","text":"用合法关键词（如 test、a、空值）建立基线：记录状态码、正文长度、命中行数、输出字段与是否有错误回显"},{"id":"data_shape","text":"确认搜索是否返回完整描述/正文：必要时用 sku_add.php 写入自有测试记录后搜索，观察结果渲染格式与字段"},{"id":"evidence_baseline","text":"将基线请求/响应报文沉淀为 search_baseline 证据（至少 2 条 http_exchange）"}],"current":"method_probe"}}
```

