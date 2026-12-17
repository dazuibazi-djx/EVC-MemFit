# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行抓取 sku_add.php 与 sku_system.php 页面源码解析输入面

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行抓取 sku_add.php 与 sku_system.php 页面源码解析输入面","identifier":"fetch_add_system_pages","next_movements":[{"content":"解析 sku_add.php 与 sku_system.php 输入面","id":"map_add_system_params_1_1_2","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"fetch_add\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET http://127.0.0.1:8081/sku_add.php 获取页面源码与表单字段，输入产出：字段名与提交方式\",\"depends_on\":[]},{\"call_id\":\"fetch_system\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET http://127.0.0.1:8081/sku_system.php 获取页面源码与表单字段，输入产出：字段名与提交方式\",\"depends_on\":[]}]"}
```

