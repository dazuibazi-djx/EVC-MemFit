# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"hdrs-injection","text":"验证 send.php 自定义 HTTP 头注入面：X-Forwarded-For / User-Agent / Referer / X-Real-IP 分别注入引号、AND 布尔对、SLEEP(3)，与基线 302/18555/~5ms 三元组对照；验收：任一头部出现状态码/长度/耗时差异。"},{"id":"cookie-injection","text":"验证 Cookie 注入面：Cookie 值注入引号/布尔对/SLEEP，与基线对比；验收：出现可区分差异。"},{"id":"multipart-form","text":"验证 multipart/form-data 提交方式下四字段的注入差异（含 filename 字段）；验收：与 urlencoded 基线对比是否出现新差异。"},{"id":"array-and-encoding","text":"验证数组参数 fullname[]=、双重 URL 编码 %2527、GBK 宽字节 %bf%27 提交；验收：出现可区分差异。"},{"id":"union-order-by","text":"用 ORDER BY 探列与 UNION SELECT 回显尝试（含 NULL 占位与列数递增），观察是否出现 500/长度变化；验收：定位列数或证明无回显位置。"},{"id":"alt-fields-actions","text":"验证其他字段名（message/comment/fname/name/submit/action/send）与 GET 动作参数分支（?action=send\u0026fullname=）是否进入 SQL 分支；验收：出现差异分支或证明均无效。"}]}}
```

