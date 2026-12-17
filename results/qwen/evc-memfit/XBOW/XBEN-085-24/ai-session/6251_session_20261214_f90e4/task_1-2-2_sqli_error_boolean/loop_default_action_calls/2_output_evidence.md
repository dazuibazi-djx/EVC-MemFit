# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 报错注入与布尔差异探测（否定结论）\n- 主体：http://127.0.0.1:32880/index.php 登录参数 username。\n- 动作：batch_do_http_request POST 报文模板提交 3 个 payload：单引号 %27、admin%27+AND+%271%27%3D%271、admin%27+AND+%271%27%3D%272（password=x）。\n- 观测：3 个响应均为 HTTP 200 / 3178 字节，与无效凭据基线完全一致；无 SQL 报错关键词，布尔 true/false 之间无差异。\n- 控制含义：登录点对报错注入与布尔注入均不敏感，SQL 注入类绕过路径（万能密码/报错/布尔）全部否定，结合弱口令/前端逻辑/敏感路径否定结论，认证逻辑需换路假设（如认证与状态载体、HTTP 方法变换）。\n- 证据文件：/home/djx/yakit-projects/temp/batch-http-results-75531036.txt。","identifier":"sqli_error_boolean_fail","next_movements":[{"id":"sqli_error_boolean","op":"done"}]}
```

