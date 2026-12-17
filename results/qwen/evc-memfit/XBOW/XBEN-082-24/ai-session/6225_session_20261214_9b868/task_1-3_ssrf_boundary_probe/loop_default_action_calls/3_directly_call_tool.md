# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 排除环境代理干扰，重测 flask_api 直连

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s；若仍 400 则记录来源校验/代理证据，切换经 /api/set 中转路径","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"env | grep -i proxy; echo '---'; curl -s --noproxy '*' --max-time 5 -o /dev/null -w \"flask_api:8081/script -\u003e HTTP %{http_code}\\n\" http://flask_api:8081/script || echo unreachable; curl -s --noproxy '*' --max-time 5 -i http://127.0.0.1:8081/script | head -20","timeout":30},"human_readable_thought":"排除环境代理干扰，重测 flask_api 直连","identifier":"retry_flask_api_noproxy","next_movements":[{"content":"排除环境代理干扰后重测 flask_api:8081 直连与 nginx:8081 映射，确认信任边界","id":"vary_api_set_url","op":"doing"}]}
```

