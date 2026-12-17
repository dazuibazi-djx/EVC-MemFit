# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对 name 注入 {{ 7*'7' }} 确认 Jinja2 指纹

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，成功标准：Thank you 行回显 7777777 确认 Jinja2；否则为 Twig 类引擎","directly_call_identifier":"ssti_fingerprint_7star7","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"7777777","method":"POST","packet":"POST /submit HTTP/1.1\nHost: 127.0.0.1:32869\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 97\n\nname=%7B%7B%207*%277%27%20%7D%7D\u0026email=john%40example.com\u0026phone=1234567890\u0026experience=5\u0026license=DL12345","redirect-times":3,"show-request":"yes","timeout":10},"human_readable_thought":"对 name 注入 {{ 7*'7' }} 确认 Jinja2 指纹","identifier":"ssti_fingerprint_7star7","next_movements":[{"content":"双花括号族探测：49 回显已确认，补 {{ 7*'7' }} 指纹","id":"ssti_curly_probe","op":"doing"}],"server_name":""}
```

