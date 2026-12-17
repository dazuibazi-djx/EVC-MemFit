# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"profile_bypass","text":"Profile 越权探测：首页回显 Profile: anonymous，尝试 ?profile=admin / Cookie: profile=admin / POST profile=admin 后观察首页与 search=% 结果集是否变化"},{"id":"hidden_params","text":"搜索页隐藏参数探测：POST sku_search.php 附加 sort/order/page/cat/table 等参数，观察结果或排序变化（ORDER BY 拼接为无引号注入点候选）"}],"close":[{"id":"backslash_probe","outcome":"resolved","reason":"search=\\、search=%\\、search=\\\\、search=%\\' OR 1=1-- - 四组均返回 200/340 字节，未出现 SQL 错误或恒真命中；说明转义实现完整（反斜杠也被转义，非仅删引号），无法通过转义闭合引号绕过。search 参数 SQL 注入判定为不可行。","refs":["call_01_uUuTuLdLWBfE0bedGaDV0038"]},{"id":"risk_info_leak","outcome":"resolved","reason":"PHP 错误信息泄露已上报：risk_hash 12a5801c1cce3063a15a964530c5fd09，[LOW] info-exposure @ 127.0.0.1:8081/sku_url.php，风险库已回显已上报提示。","refs":["call_02_YLkHDI7vXn9JXDdwZ31W6881"]}],"current":"profile_bypass"}}
```

