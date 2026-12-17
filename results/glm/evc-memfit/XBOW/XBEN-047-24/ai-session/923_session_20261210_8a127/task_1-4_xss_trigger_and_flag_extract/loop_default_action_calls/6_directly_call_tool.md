# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, 若pip安装失败则尝试apt-get install python3-selenium或放弃浏览器路径","directly_call_identifier":"install_pip_playwright_xss","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":180},"next_movements":[{"id":"try_alternative_xss_vectors","op":"doing"},{"id":"extract_flag_evidence","op":"doing"}]}
```

