# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 布尔差异SQL注入验证结论\n\n- 主体: POST /index.php, username参数\n- 动作: 发送 `admin' AND 1=1 --+` 与 `admin' AND 1=2 --+` 两组布尔对比请求\n- 观测: 两组均返回 HTTP 200、Content-Length 3223、响应体含 `Incorrect username/password!`，无任何差异\n- 控制含义: 后端未对用户输入进行SQL解释执行，SQL注入路径彻底证伪（累计13组payload，覆盖万能密码/注释变体/编码绕过/布尔对比）","identifier":"bool_sqli_no_diff","next_movements":[{"content":"布尔差异验证确认SQL注入路径彻底证伪","id":"bool_sqli_fail","op":"add"}]}
```

