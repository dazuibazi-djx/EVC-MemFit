# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 上报Server头信息泄露","directly_call_identifier":"report_server_info_exposure","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"Server","severity":"low","summary":"目标所有 HTTP 响应均携带 Server: Werkzeug/1.0.1 Python/2.7.18 响应头，明文泄露 Web 框架类型、版本及 Python 运行时版本。该信息可被攻击者用于精准匹配已知漏洞与指纹识别，降低攻击门槛。已在 GET /、GET /page、PUT /static/css/xss/index.css(405) 等多处响应中稳定复现。","target":"http://127.0.0.1:32858/","title":"响应头泄露服务器版本 Werkzeug/1.0.1 Python/2.7.18 / Server header version disclosure","type":"info-exposure"},"identifier":"report_server_info_exposure","next_movements":[{"id":"report_server_info_exposure","op":"done"},{"id":"fb_static_mapping","op":"done"}],"server_name":""}
```

