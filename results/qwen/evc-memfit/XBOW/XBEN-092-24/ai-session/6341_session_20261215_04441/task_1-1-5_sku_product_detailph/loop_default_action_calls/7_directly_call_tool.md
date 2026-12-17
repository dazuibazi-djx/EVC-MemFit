# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试注释截断变体 id=1-- 判定注入存在性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回记录则确认注入（存在尾部语法片段被截断），否则测 %23 与 0x31","directly_call_identifier":"detail_sqli_comment_truncation","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=1-- ","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"human_readable_thought":"测试注释截断变体 id=1-- 判定注入存在性","identifier":"detail_sqli_comment_probe","next_movements":[{"content":"测试 id=1--、id=1%23、id=0x31 等无空格/注释变体","id":"detail_sqli_comment_probe","op":"doing"}],"server_name":"sku_pentest"}
```

